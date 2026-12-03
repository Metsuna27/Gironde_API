package routes

import (
	"net/http"

	"example.com/Gironde_API_G5/handlers"
	"example.com/Gironde_API_G5/middleware"
	"example.com/Gironde_API_G5/models"
)

func RegisterAnnonceRoutes(
	mux *http.ServeMux,
	annonceHandler *handlers.AnnonceHTTPHandler,
) {

	mux.HandleFunc(
		"GET /api/annonces",
		annonceHandler.GetAnnonces,
	)

	mux.HandleFunc(
		"GET /api/annonces/{id}",
		annonceHandler.GetAnnonceByID,
	)

	mux.Handle(
		"POST /api/annonces",
		middleware.AuthMiddleware(
			middleware.RoleMiddleware(models.RoleAdmin)(
				http.HandlerFunc(annonceHandler.CreateAnnonce),
			),
		),
	)

	mux.Handle(
		"PATCH /api/annonces/{id}",
		middleware.AuthMiddleware(
			middleware.RoleMiddleware(models.RoleAdmin)(
				http.HandlerFunc(annonceHandler.UpdateAnnonceByID),
			),
		),
	)

	mux.Handle(
		"DELETE /api/annonces/{id}",
		middleware.AuthMiddleware(
			middleware.RoleMiddleware(models.RoleAdmin)(
				http.HandlerFunc(annonceHandler.DeleteAnnonceByID),
			),
		),
	)

	mux.Handle(
		"POST /api/annonces/import",
		middleware.AuthMiddleware(
			middleware.RoleMiddleware(models.RoleAdmin)(
				http.HandlerFunc(annonceHandler.ImportAnnonces),
			),
		),
	)

	mux.Handle(
		"GET /api/annonces/export",
		middleware.AuthMiddleware(
			middleware.RoleMiddleware(models.RoleAdmin)(
				http.HandlerFunc(annonceHandler.ExportAnnonces),
			),
		),
	)
}
