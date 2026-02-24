package handlers

import (
	"encoding/json"
	"net/http"

	dockerclient "github.com/commandplane/backend/internal/docker"
	"github.com/commandplane/backend/internal/db"
	"github.com/commandplane/backend/internal/models"
	"github.com/go-chi/chi/v5"
)

type EnvironmentHandler struct {
	db     *db.DB
	docker *dockerclient.Client
}

func NewEnvironmentHandler(database *db.DB, dockerClient *dockerclient.Client) *EnvironmentHandler {
	return &EnvironmentHandler{db: database, docker: dockerClient}
}

func (h *EnvironmentHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")

	rows, err := h.db.Pool.Query(r.Context(),
		`SELECT id, project_id, name, slug, type, created_at, updated_at FROM environments WHERE project_id = $1 ORDER BY created_at ASC`,
		projectID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list environments")
		return
	}
	defer rows.Close()

	envs := []models.Environment{}
	for rows.Next() {
		var env models.Environment
		rows.Scan(&env.ID, &env.ProjectID, &env.Name, &env.Slug, &env.Type, &env.CreatedAt, &env.UpdatedAt)
		envs = append(envs, env)
	}

	respondJSON(w, http.StatusOK, envs)
}

func (h *EnvironmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")

	var req models.CreateEnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	envType := req.Type
	if envType == "" {
		envType = "custom"
	}

	slug := slugify(req.Name)

	env := &models.Environment{}
	err := h.db.Pool.QueryRow(r.Context(),
		`INSERT INTO environments (project_id, name, slug, type) VALUES ($1, $2, $3, $4)
		 RETURNING id, project_id, name, slug, type, created_at, updated_at`,
		projectID, req.Name, slug, envType,
	).Scan(&env.ID, &env.ProjectID, &env.Name, &env.Slug, &env.Type, &env.CreatedAt, &env.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusConflict, "environment already exists")
		return
	}

	// If cloning from another environment, copy env vars
	if req.CloneFrom != "" {
		rows, _ := h.db.Pool.Query(r.Context(),
			`SELECT key, value, is_secret FROM env_variables WHERE environment_id = $1`,
			req.CloneFrom,
		)
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var key, value string
				var isSecret bool
				rows.Scan(&key, &value, &isSecret)
				h.db.Pool.Exec(r.Context(),
					`INSERT INTO env_variables (environment_id, key, value, is_secret) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
					env.ID, key, value, isSecret,
				)
			}
		}
	}

	respondJSON(w, http.StatusCreated, env)
}

func (h *EnvironmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")

	env := &models.Environment{}
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, project_id, name, slug, type, created_at, updated_at FROM environments WHERE id = $1`,
		envID,
	).Scan(&env.ID, &env.ProjectID, &env.Name, &env.Slug, &env.Type, &env.CreatedAt, &env.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "environment not found")
		return
	}

	respondJSON(w, http.StatusOK, env)
}

func (h *EnvironmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")

	_, err := h.db.Pool.Exec(r.Context(),
		`DELETE FROM environments WHERE id = $1`,
		envID,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "environment not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "environment deleted"})
}

func (h *EnvironmentHandler) GetResolvedEnvVars(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")
	envID := chi.URLParam(r, "envId")

	// Get base vars
	baseVars := map[string]models.EnvVariable{}
	rows, _ := h.db.Pool.Query(r.Context(),
		`SELECT id, project_id, key, value, is_secret, created_at FROM base_env_variables WHERE project_id = $1`,
		projectID,
	)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var v models.EnvVariable
			rows.Scan(&v.ID, &v.ProjectID, &v.Key, &v.Value, &v.IsSecret, &v.CreatedAt)
			v.IsInherited = true
			baseVars[v.Key] = v
		}
	}

	// Get env-specific vars (override base)
	envRows, _ := h.db.Pool.Query(r.Context(),
		`SELECT id, environment_id, key, value, is_secret, created_at FROM env_variables WHERE environment_id = $1`,
		envID,
	)
	if envRows != nil {
		defer envRows.Close()
		for envRows.Next() {
			var v models.EnvVariable
			envRows.Scan(&v.ID, &v.EnvironmentID, &v.Key, &v.Value, &v.IsSecret, &v.CreatedAt)
			v.IsInherited = false
			baseVars[v.Key] = v
		}
	}

	// Convert to slice
	result := []models.EnvVariable{}
	for _, v := range baseVars {
		result = append(result, v)
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *EnvironmentHandler) UpsertEnvVars(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")

	var req models.UpsertEnvVarsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tx, err := h.db.Pool.Begin(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to begin transaction")
		return
	}
	defer tx.Rollback(r.Context())

	tx.Exec(r.Context(), `DELETE FROM env_variables WHERE environment_id = $1`, envID)

	for _, v := range req.Variables {
		tx.Exec(r.Context(),
			`INSERT INTO env_variables (environment_id, key, value, is_secret) VALUES ($1, $2, $3, $4)`,
			envID, v.Key, v.Value, v.IsSecret,
		)
	}

	if err := tx.Commit(r.Context()); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to save env vars")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "env vars saved"})
}
