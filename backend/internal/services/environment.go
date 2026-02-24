package services

import (
	"github.com/commandplane/backend/internal/db"
)

type EnvironmentService struct {
	db *db.DB
}

func NewEnvironmentService(database *db.DB) *EnvironmentService {
	return &EnvironmentService{db: database}
}
