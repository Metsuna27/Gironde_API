package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"

	"example.com/Gironde_API_G5/reseau/database"
	reseaupb "example.com/Gironde_API_G5/reseau/pb/proto"
	"example.com/Gironde_API_G5/reseau/repositories"
	"example.com/Gironde_API_G5/reseau/server"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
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

	databaseName := os.Getenv("RESEAU_MONGODB_DATABASE")
	if databaseName == "" {
		databaseName = "reseau_gironde"
	}

	address := os.Getenv("RESEAU_GRPC_ADDR")
	if address == "" {
		address = "127.0.0.1:50052"
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	placeRepository := repositories.NewPlaceRepository(client.Database(databaseName))
	reseaupb.RegisterPlaceServiceServer(grpcServer, server.NewPlaceServer(placeRepository))

	log.Println("Serveur Réseau gRPC démarré sur " + address)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
