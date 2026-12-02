package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/Gironde_API_G5/database"
	"example.com/Gironde_API_G5/handlers"
	"example.com/Gironde_API_G5/repositories"
	"example.com/Gironde_API_G5/routes"
	"example.com/Gironde_API_G5/services"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Impossible de charger le fichier .env")
	}

	client, err := database.ConnectMongoDB()

	if err != nil {
		log.Fatal(err)
	}

	defer client.Disconnect(context.Background())

	dbName := os.Getenv("MONGODB_DATABASE")

	if dbName == "" {
		log.Fatal("MONGODB_DATABASE manquant")
	}

	db := client.Database(dbName)

	userRepository := repositories.NewUserRepository(db)

	authService := services.NewAuthService(userRepository)

	authHandler := handlers.NewAuthHTTPHandler(authService)

	annonceRepository := repositories.NewAnnonceRepository(db)
	annonceService := services.NewAnnonceService(annonceRepository)

	reseauAddress := os.Getenv("RESEAU_GRPC_ADDR")
	if reseauAddress == "" {
		reseauAddress = "127.0.0.1:50052"
	}

	reseauClient, err := services.NewReseauClient(reseauAddress)
	if err != nil {
		log.Fatal("Connexion au serveur Réseau: ", err)
	}
	defer reseauClient.Close()

	annonceHandler := handlers.NewAnnonceHTTPHandler(annonceService, reseauClient)

	mux := http.NewServeMux()

	routes.RegisterAuthRoutes(mux, authHandler)
	routes.RegisterAnnonceRoutes(mux, annonceHandler)

	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("API Agence opérationnelle"))
	})

	port := os.Getenv("API_PORT")

	if port == "" {
		port = "8080"
	}

	host := os.Getenv("API_HOST")

	if host == "" {
		host = "127.0.0.1"
	}

	server := &http.Server{
		Addr:              host + ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("API REST démarrée sur le port " + port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
