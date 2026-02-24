package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Name         string    `json:"name" db:"name"`
	Role         string    `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Project struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	Description string    `json:"description" db:"description"`
	OwnerID     uuid.UUID `json:"owner_id" db:"owner_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`

	// Joined
	Environments []Environment `json:"environments,omitempty"`
	BaseEnvVars  []EnvVariable `json:"base_env_vars,omitempty"`
}

type Environment struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ProjectID uuid.UUID `json:"project_id" db:"project_id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	Type      string    `json:"type" db:"type"` // dev, staging, production, custom
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Joined
	Services    []Service         `json:"services,omitempty"`
	EnvVars     []EnvVariable     `json:"env_vars,omitempty"`
	ResolvedEnv map[string]string `json:"resolved_env,omitempty"`
}

type EnvVariable struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	EnvironmentID *uuid.UUID `json:"environment_id,omitempty" db:"environment_id"`
	ProjectID     *uuid.UUID `json:"project_id,omitempty" db:"project_id"`
	Key           string     `json:"key" db:"key"`
	Value         string     `json:"value" db:"value"`
	IsSecret      bool       `json:"is_secret" db:"is_secret"`
	IsInherited   bool       `json:"is_inherited,omitempty"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

type Service struct {
	ID              uuid.UUID `json:"id" db:"id"`
	EnvironmentID   uuid.UUID `json:"environment_id" db:"environment_id"`
	Name            string    `json:"name" db:"name"`
	Slug            string    `json:"slug" db:"slug"`
	DockerImage     string    `json:"docker_image" db:"docker_image"`
	Port            int       `json:"port" db:"port"`
	ExposeType      string    `json:"expose_type" db:"expose_type"` // none, port, domain
	ExposedPort     *int      `json:"exposed_port,omitempty" db:"exposed_port"`
	DomainName      *string   `json:"domain_name,omitempty" db:"domain_name"`
	HealthcheckPath string    `json:"healthcheck_path" db:"healthcheck_path"`
	Replicas        int       `json:"replicas" db:"replicas"`
	ActiveSlot      string    `json:"active_slot" db:"active_slot"` // blue, green
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`

	// Computed
	Status      string `json:"status,omitempty"` // running, stopped, deploying
	ContainerID string `json:"container_id,omitempty"`
}

type Deployment struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceID   uuid.UUID  `json:"service_id" db:"service_id"`
	DockerImage string     `json:"docker_image" db:"docker_image"`
	Status      string     `json:"status" db:"status"`
	Slot        string     `json:"slot" db:"slot"`
	ContainerID string     `json:"container_id" db:"container_id"`
	Logs        string     `json:"logs" db:"logs"`
	DeployedBy  *uuid.UUID `json:"deployed_by,omitempty" db:"deployed_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// Request/Response DTOs
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateEnvironmentRequest struct {
	Name      string `json:"name"`
	Type      string `json:"type"`      // dev, staging, production, custom
	CloneFrom string `json:"clone_from,omitempty"` // environment ID to clone from
}

type UpsertEnvVarsRequest struct {
	Variables []struct {
		Key      string `json:"key"`
		Value    string `json:"value"`
		IsSecret bool   `json:"is_secret"`
	} `json:"variables"`
}

type CreateServiceRequest struct {
	Name            string  `json:"name"`
	DockerImage     string  `json:"docker_image"`
	Port            int     `json:"port"`
	ExposeType      string  `json:"expose_type"`
	ExposedPort     *int    `json:"exposed_port,omitempty"`
	DomainName      *string `json:"domain_name,omitempty"`
	HealthcheckPath string  `json:"healthcheck_path"`
	Replicas        int     `json:"replicas"`
}

type DeployRequest struct {
	DockerImage string `json:"docker_image,omitempty"` // optional, uses service image if not set
}

type APIError struct {
	Error string `json:"error"`
}

type APIResponse struct {
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}
