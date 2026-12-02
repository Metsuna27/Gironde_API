package services

import (
	"context"
	"time"

	"example.com/Gironde_API_G5/models"
	reseaupb "example.com/Gironde_API_G5/reseaupb/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ReseauClient struct {
	connection *grpc.ClientConn
	client     reseaupb.PlaceServiceClient
}

func NewReseauClient(address string) (*ReseauClient, error) {
	connection, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &ReseauClient{
		connection: connection,
		client:     reseaupb.NewPlaceServiceClient(connection),
	}, nil
}

func (c *ReseauClient) Close() error {
	return c.connection.Close()
}

func (c *ReseauClient) GetPlacesByPostalCode(
	ctx context.Context,
	codePostal string,
) ([]models.Place, error) {
	requestContext, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	response, err := c.client.GetPlacesByPostalCode(
		requestContext,
		&reseaupb.GetPlacesRequest{CodePostal: codePostal},
	)
	if err != nil {
		return nil, err
	}

	places := make([]models.Place, 0, len(response.GetPlaces()))
	for _, place := range response.GetPlaces() {
		places = append(places, models.Place{
			ID:          place.GetId(),
			Titre:       place.GetTitre(),
			Categorie:   place.GetCategorie(),
			Rue:         place.GetRue(),
			CodePostal:  place.GetCodePostal(),
			Ville:       place.GetVille(),
			Departement: place.GetDepartement(),
			Longitude:   place.GetLongitude(),
			Latitude:    place.GetLatitude(),
		})
	}

	return places, nil
}
