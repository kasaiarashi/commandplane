package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/commandplane/backend/internal/db"
	"github.com/commandplane/backend/internal/models"
	"github.com/go-chi/chi/v5"
)

type ServiceHandler struct {
	db *db.DB
}

func NewServiceHandler(database *db.DB) *ServiceHandler {
	return &ServiceHandler{db: database}
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")

	rows, err := h.db.Pool.Query(r.Context(),
		`SELECT id, environment_id, name, slug, docker_image, port, expose_type,
		 exposed_port, domain_name, healthcheck_path, replicas, active_slot, created_at, updated_at
		 FROM services WHERE environment_id = $1 ORDER BY created_at ASC`,
		envID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list services")
		return
	}
	defer rows.Close()

	services := []models.Service{}
	for rows.Next() {
		var s models.Service
		rows.Scan(&s.ID, &s.EnvironmentID, &s.Name, &s.Slug, &s.DockerImage, &s.Port,
			&s.ExposeType, &s.ExposedPort, &s.DomainName, &s.HealthcheckPath,
			&s.Replicas, &s.ActiveSlot, &s.CreatedAt, &s.UpdatedAt)
		services = append(services, s)
	}

	respondJSON(w, http.StatusOK, services)
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")

	var req models.CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.DockerImage == "" {
		respondError(w, http.StatusBadRequest, "name and docker_image are required")
		return
	}

	if req.Port == 0 {
		req.Port = 3000
	}

	if req.HealthcheckPath == "" {
		req.HealthcheckPath = "/health"
	}

	if req.Replicas == 0 {
		req.Replicas = 1
	}

	slug := slugify(req.Name)

	svc := &models.Service{}
	err := h.db.Pool.QueryRow(r.Context(),
		`INSERT INTO services (environment_id, name, slug, docker_image, port, expose_type, exposed_port, domain_name, healthcheck_path, replicas)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id, environment_id, name, slug, docker_image, port, expose_type, exposed_port, domain_name, healthcheck_path, replicas, active_slot, created_at, updated_at`,
		envID, req.Name, slug, req.DockerImage, req.Port, req.ExposeType,
		req.ExposedPort, req.DomainName, req.HealthcheckPath, req.Replicas,
	).Scan(&svc.ID, &svc.EnvironmentID, &svc.Name, &svc.Slug, &svc.DockerImage, &svc.Port,
		&svc.ExposeType, &svc.ExposedPort, &svc.DomainName, &svc.HealthcheckPath,
		&svc.Replicas, &svc.ActiveSlot, &svc.CreatedAt, &svc.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusConflict, "service already exists")
		return
	}

	respondJSON(w, http.StatusCreated, svc)
}

func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")

	svc := &models.Service{}
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, environment_id, name, slug, docker_image, port, expose_type,
		 exposed_port, domain_name, healthcheck_path, replicas, active_slot, created_at, updated_at
		 FROM services WHERE id = $1`,
		serviceID,
	).Scan(&svc.ID, &svc.EnvironmentID, &svc.Name, &svc.Slug, &svc.DockerImage, &svc.Port,
		&svc.ExposeType, &svc.ExposedPort, &svc.DomainName, &svc.HealthcheckPath,
		&svc.Replicas, &svc.ActiveSlot, &svc.CreatedAt, &svc.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}

	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")

	var req models.CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	svc := &models.Service{}
	err := h.db.Pool.QueryRow(r.Context(),
		`UPDATE services SET name = $1, docker_image = $2, port = $3, expose_type = $4,
		 exposed_port = $5, domain_name = $6, healthcheck_path = $7, replicas = $8, updated_at = NOW()
		 WHERE id = $9
		 RETURNING id, environment_id, name, slug, docker_image, port, expose_type, exposed_port, domain_name, healthcheck_path, replicas, active_slot, created_at, updated_at`,
		req.Name, req.DockerImage, req.Port, req.ExposeType, req.ExposedPort,
		req.DomainName, req.HealthcheckPath, req.Replicas, serviceID,
	).Scan(&svc.ID, &svc.EnvironmentID, &svc.Name, &svc.Slug, &svc.DockerImage, &svc.Port,
		&svc.ExposeType, &svc.ExposedPort, &svc.DomainName, &svc.HealthcheckPath,
		&svc.Replicas, &svc.ActiveSlot, &svc.CreatedAt, &svc.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}

	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	serviceID := chi.URLParam(r, "serviceId")

	_, err := h.db.Pool.Exec(r.Context(),
		`DELETE FROM services WHERE id = $1`,
		serviceID,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "service not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "service deleted"})
}
