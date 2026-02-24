package api

import (
	"net/http"

	"github.com/commandplane/backend/internal/api/handlers"
	"github.com/commandplane/backend/internal/api/middleware"
	"github.com/commandplane/backend/internal/config"
	"github.com/commandplane/backend/internal/db"
	dockerclient "github.com/commandplane/backend/internal/docker"
	"github.com/commandplane/backend/internal/proxy"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(cfg *config.Config, database *db.DB, dockerClient *dockerclient.Client) http.Handler {
	r := chi.NewRouter()

	// Middlewares
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Initialize handlers
	orchestrator := dockerclient.NewOrchestrator(dockerClient)
	caddyClient := proxy.NewCaddyClient(cfg.CaddyAdminURL)

	authHandler := handlers.NewAuthHandler(database, cfg.JWTSecret)
	projectHandler := handlers.NewProjectHandler(database)
	envHandler := handlers.NewEnvironmentHandler(database, dockerClient)
	serviceHandler := handlers.NewServiceHandler(database)
	deployHandler := handlers.NewDeploymentHandler(database, orchestrator, caddyClient)
	systemHandler := handlers.NewSystemHandler(dockerClient)

	// Public routes
	r.Get("/health", systemHandler.Health)

	r.Route("/api", func(r chi.Router) {
		// Auth routes
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(cfg.JWTSecret))

			r.Get("/auth/me", authHandler.Me)
			r.Get("/system/stats", systemHandler.GetStats)

			// Projects
			r.Route("/projects", func(r chi.Router) {
				r.Get("/", projectHandler.List)
				r.Post("/", projectHandler.Create)
				r.Route("/{projectId}", func(r chi.Router) {
					r.Get("/", projectHandler.Get)
					r.Put("/", projectHandler.Update)
					r.Delete("/", projectHandler.Delete)

					// Base env vars
					r.Get("/env-vars", projectHandler.GetBaseEnvVars)
					r.Put("/env-vars", projectHandler.UpsertBaseEnvVars)

					// Environments
					r.Route("/environments", func(r chi.Router) {
						r.Get("/", envHandler.List)
						r.Post("/", envHandler.Create)
						r.Route("/{envId}", func(r chi.Router) {
							r.Get("/", envHandler.Get)
							r.Delete("/", envHandler.Delete)

							// Env vars
							r.Get("/env-vars", envHandler.GetResolvedEnvVars)
							r.Put("/env-vars", envHandler.UpsertEnvVars)

							// Services
							r.Route("/services", func(r chi.Router) {
								r.Get("/", serviceHandler.List)
								r.Post("/", serviceHandler.Create)
								r.Route("/{serviceId}", func(r chi.Router) {
									r.Get("/", serviceHandler.Get)
									r.Put("/", serviceHandler.Update)
									r.Delete("/", serviceHandler.Delete)

									// Deployments
									r.Post("/deploy", deployHandler.Deploy)
									r.Post("/rollback", deployHandler.Rollback)
									r.Get("/logs", deployHandler.GetLogs)
								})
							})
						})
					})
				})
			})

			// Deployment status
			r.Get("/deployments/{deploymentId}", deployHandler.GetDeploymentStatus)
		})
	})

	return r
}
