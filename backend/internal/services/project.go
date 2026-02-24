package services

import (
	"github.com/commandplane/backend/internal/db"
)

type ProjectService struct {
	db *db.DB
}

func NewProjectService(database *db.DB) *ProjectService {
	return &ProjectService{db: database}
}
