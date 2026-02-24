package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/commandplane/backend/internal/api/middleware"
	"github.com/commandplane/backend/internal/db"
	dockerclient "github.com/commandplane/backend/internal/docker"
	"github.com/commandplane/backend/internal/models"
	"github.com/commandplane/backend/internal/proxy"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type DeploymentHandler struct {
	db           *db.DB
	orchestrator *dockerclient.Orchestrator
	caddy        *proxy.CaddyClient
}

func NewDeploymentHandler(database *db.DB, orch *dockerclient.Orchestrator, caddy *proxy.CaddyClient) *DeploymentHandler {
	return &DeploymentHandler{db: database, orchestrator: orch, caddy: caddy}
}

func (h *DeploymentHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")
	envID := chi.URLParam(r, "envId")
	projectID := chi.URLParam(r, "projectId")
	userID, _ := middleware.GetUserID(r.Context())

	var req models.DeployRequest
	json.NewDecoder(r.Body).Decode(&req)

	// Get service
	svc := &models.Service{}
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, environment_id, name, slug, docker_image, port, expose_type,
		 exposed_port, domain_name, healthcheck_path, replicas, active_slot FROM services WHERE id = $1`,
		serviceID,
	).Scan(&svc.ID, &svc.EnvironmentID, &svc.Name, &svc.Slug, &svc.DockerImage, &svc.Port,
		&svc.ExposeType, &svc.ExposedPort, &svc.DomainName, &svc.HealthcheckPath,
		&svc.Replicas, &svc.ActiveSlot)
	if err != nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}

	// Get project and environment slugs
	var projectSlug, envSlug, envType string
	h.db.Pool.QueryRow(r.Context(),
		`SELECT p.slug, e.slug, e.type FROM projects p
		 JOIN environments e ON e.project_id = p.id
		 WHERE e.id = $1 AND p.id = $2`,
		envID, projectID,
	).Scan(&projectSlug, &envSlug, &envType)

	// Build resolved env vars
	envVars := map[string]string{}
	// Get base vars
	baseRows, _ := h.db.Pool.Query(r.Context(),
		`SELECT key, value FROM base_env_variables WHERE project_id = $1`,
		projectID,
	)
	if baseRows != nil {
		defer baseRows.Close()
		for baseRows.Next() {
			var k, v string
			baseRows.Scan(&k, &v)
			envVars[k] = v
		}
	}
	// Get env vars (override base)
	envRows, _ := h.db.Pool.Query(r.Context(),
		`SELECT key, value FROM env_variables WHERE environment_id = $1`,
		envID,
	)
	if envRows != nil {
		defer envRows.Close()
		for envRows.Next() {
			var k, v string
			envRows.Scan(&k, &v)
			envVars[k] = v
		}
	}

	image := svc.DockerImage
	if req.DockerImage != "" {
		image = req.DockerImage
	}

	isBlueGreen := envType == "production"

	// Create deployment record
	deploymentID := uuid.New()
	h.db.Pool.Exec(r.Context(),
		`INSERT INTO deployments (id, service_id, docker_image, status, slot, deployed_by) VALUES ($1, $2, $3, 'running', $4, $5)`,
		deploymentID, svc.ID, image, svc.ActiveSlot, userID,
	)

	// Deploy asynchronously
	go func() {
		ctx := context.Background()
		cfg := dockerclient.DeployConfig{
			ProjectSlug: projectSlug,
			EnvSlug:     envSlug,
			ServiceSlug: svc.Slug,
			Image:       image,
			Port:        svc.Port,
			EnvVars:     envVars,
			ExposeType:  svc.ExposeType,
			ExposedPort: svc.ExposedPort,
			DomainName:  svc.DomainName,
			HealthPath:  svc.HealthcheckPath,
			IsBlueGreen: isBlueGreen,
			ActiveSlot:  svc.ActiveSlot,
			Replicas:    svc.Replicas,
		}

		result, err := h.orchestrator.Deploy(ctx, cfg)
		if err != nil {
			h.db.Pool.Exec(ctx,
				`UPDATE deployments SET status = 'failed', logs = $1, completed_at = NOW() WHERE id = $2`,
				err.Error(), deploymentID,
			)
			return
		}

		// Update service active slot
		h.db.Pool.Exec(ctx,
			`UPDATE services SET active_slot = $1, updated_at = NOW() WHERE id = $2`,
			result.Slot, svc.ID,
		)

		// Update proxy if domain exposed
		if svc.ExposeType == "domain" && svc.DomainName != nil {
			containerName := fmt.Sprintf("cp-%s-%s-%s-%s", projectSlug, envSlug, svc.Slug, result.Slot)
			upstreamAddr := fmt.Sprintf("%s:%d", containerName, svc.Port)
			routeID := proxy.RouteID(projectSlug, envSlug, svc.Slug)
			h.caddy.UpsertRoute(routeID, *svc.DomainName, upstreamAddr)
		}

		completedAt := time.Now()
		h.db.Pool.Exec(ctx,
			`UPDATE deployments SET status = 'success', container_id = $1, slot = $2, completed_at = $3 WHERE id = $4`,
			result.ContainerID, result.Slot, completedAt, deploymentID,
		)
	}()

	respondJSON(w, http.StatusAccepted, map[string]string{
		"deployment_id": deploymentID.String(),
		"message":       "deployment started",
	})
}

func (h *DeploymentHandler) Rollback(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")

	svc := &models.Service{}
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, environment_id, name, slug, docker_image, port, expose_type,
		 exposed_port, domain_name, healthcheck_path, replicas, active_slot FROM services WHERE id = $1`,
		serviceID,
	).Scan(&svc.ID, &svc.EnvironmentID, &svc.Name, &svc.Slug, &svc.DockerImage, &svc.Port,
		&svc.ExposeType, &svc.ExposedPort, &svc.DomainName, &svc.HealthcheckPath,
		&svc.Replicas, &svc.ActiveSlot)
	if err != nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}

	// Switch to opposite slot
	newSlot := "green"
	if svc.ActiveSlot == "green" {
		newSlot = "blue"
	}

	h.db.Pool.Exec(r.Context(),
		`UPDATE services SET active_slot = $1, updated_at = NOW() WHERE id = $2`,
		newSlot, svc.ID,
	)

	respondJSON(w, http.StatusOK, map[string]string{
		"message":  "rolled back",
		"new_slot": newSlot,
	})
}

func (h *DeploymentHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")

	rows, err := h.db.Pool.Query(r.Context(),
		`SELECT id, service_id, docker_image, status, slot, container_id, logs, deployed_by, created_at, completed_at
		 FROM deployments WHERE service_id = $1 ORDER BY created_at DESC LIMIT 20`,
		serviceID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get deployments")
		return
	}
	defer rows.Close()

	deployments := []models.Deployment{}
	for rows.Next() {
		var d models.Deployment
		rows.Scan(&d.ID, &d.ServiceID, &d.DockerImage, &d.Status, &d.Slot, &d.ContainerID, &d.Logs, &d.DeployedBy, &d.CreatedAt, &d.CompletedAt)
		deployments = append(deployments, d)
	}

	respondJSON(w, http.StatusOK, deployments)
}

func (h *DeploymentHandler) GetDeploymentStatus(w http.ResponseWriter, r *http.Request) {
	deploymentID := chi.URLParam(r, "deploymentId")

	var d models.Deployment
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, service_id, docker_image, status, slot, container_id, logs, created_at, completed_at
		 FROM deployments WHERE id = $1`,
		deploymentID,
	).Scan(&d.ID, &d.ServiceID, &d.DockerImage, &d.Status, &d.Slot, &d.ContainerID, &d.Logs, &d.CreatedAt, &d.CompletedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "deployment not found")
		return
	}

	respondJSON(w, http.StatusOK, d)
}
