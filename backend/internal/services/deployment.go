package services

import (
	"github.com/commandplane/backend/internal/db"
)

type DeploymentService struct {
	db *db.DB
}

func NewDeploymentService(database *db.DB) *DeploymentService {
	return &DeploymentService{db: database}
}
