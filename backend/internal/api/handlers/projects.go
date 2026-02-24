package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/commandplane/backend/internal/api/middleware"
	"github.com/commandplane/backend/internal/db"
	"github.com/commandplane/backend/internal/models"
	"github.com/go-chi/chi/v5"
)

type ProjectHandler struct {
	db *db.DB
}

func NewProjectHandler(database *db.DB) *ProjectHandler {
	return &ProjectHandler{db: database}
}

func slugify(s string) string {
	s = strings.ToLower(s)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	rows, err := h.db.Pool.Query(r.Context(),
		`SELECT id, name, slug, description, owner_id, created_at, updated_at
		 FROM projects WHERE owner_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list projects")
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.OwnerID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		projects = append(projects, p)
	}

	respondJSON(w, http.StatusOK, projects)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	slug := slugify(req.Name)

	project := &models.Project{}
	err := h.db.Pool.QueryRow(r.Context(),
		`INSERT INTO projects (name, slug, description, owner_id) VALUES ($1, $2, $3, $4)
		 RETURNING id, name, slug, description, owner_id, created_at, updated_at`,
		req.Name, slug, req.Description, userID,
	).Scan(&project.ID, &project.Name, &project.Slug, &project.Description, &project.OwnerID, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusConflict, "project name already exists")
		return
	}

	respondJSON(w, http.StatusCreated, project)
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")
	userID, _ := middleware.GetUserID(r.Context())

	project := &models.Project{}
	err := h.db.Pool.QueryRow(r.Context(),
		`SELECT id, name, slug, description, owner_id, created_at, updated_at
		 FROM projects WHERE id = $1 AND owner_id = $2`,
		projectID, userID,
	).Scan(&project.ID, &project.Name, &project.Slug, &project.Description, &project.OwnerID, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}

	// Load environments
	rows, _ := h.db.Pool.Query(r.Context(),
		`SELECT id, project_id, name, slug, type, created_at, updated_at FROM environments WHERE project_id = $1 ORDER BY created_at ASC`,
		project.ID,
	)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var env models.Environment
			rows.Scan(&env.ID, &env.ProjectID, &env.Name, &env.Slug, &env.Type, &env.CreatedAt, &env.UpdatedAt)
			project.Environments = append(project.Environments, env)
		}
	}

	respondJSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")
	userID, _ := middleware.GetUserID(r.Context())

	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	project := &models.Project{}
	err := h.db.Pool.QueryRow(r.Context(),
		`UPDATE projects SET name = $1, description = $2, updated_at = NOW()
		 WHERE id = $3 AND owner_id = $4
		 RETURNING id, name, slug, description, owner_id, created_at, updated_at`,
		req.Name, req.Description, projectID, userID,
	).Scan(&project.ID, &project.Name, &project.Slug, &project.Description, &project.OwnerID, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}

	respondJSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")
	userID, _ := middleware.GetUserID(r.Context())

	_, err := h.db.Pool.Exec(r.Context(),
		`DELETE FROM projects WHERE id = $1 AND owner_id = $2`,
		projectID, userID,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "project deleted"})
}

func (h *ProjectHandler) GetBaseEnvVars(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")

	rows, err := h.db.Pool.Query(r.Context(),
		`SELECT id, project_id, key, value, is_secret, created_at FROM base_env_variables WHERE project_id = $1 ORDER BY key`,
		projectID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get env vars")
		return
	}
	defer rows.Close()

	vars := []models.EnvVariable{}
	for rows.Next() {
		var v models.EnvVariable
		rows.Scan(&v.ID, &v.ProjectID, &v.Key, &v.Value, &v.IsSecret, &v.CreatedAt)
		vars = append(vars, v)
	}

	respondJSON(w, http.StatusOK, vars)
}

func (h *ProjectHandler) UpsertBaseEnvVars(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectId")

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

	// Delete existing
	tx.Exec(r.Context(), `DELETE FROM base_env_variables WHERE project_id = $1`, projectID)

	// Insert new
	for _, v := range req.Variables {
		tx.Exec(r.Context(),
			`INSERT INTO base_env_variables (project_id, key, value, is_secret) VALUES ($1, $2, $3, $4)`,
			projectID, v.Key, v.Value, v.IsSecret,
		)
	}

	if err := tx.Commit(r.Context()); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to save env vars")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "env vars saved"})
}
