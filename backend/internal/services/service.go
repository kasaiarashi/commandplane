package services

import (
	"github.com/commandplane/backend/internal/db"
)

type ServiceService struct {
	db *db.DB
}

func NewServiceService(database *db.DB) *ServiceService {
	return &ServiceService{db: database}
}
