package server

import (
	"context"
	"strings"

	"example.com/Gironde_API_G5/reseau/models"
	reseaupb "example.com/Gironde_API_G5/reseau/pb/proto"
	"example.com/Gironde_API_G5/reseau/repositories"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PlaceServer struct {
	reseaupb.UnimplementedPlaceServiceServer
	repository *repositories.PlaceRepository
}

func NewPlaceServer(repository *repositories.PlaceRepository) *PlaceServer {
	return &PlaceServer{repository: repository}
}

func (s *PlaceServer) GetPlacesByPostalCode(
	ctx context.Context,
	req *reseaupb.GetPlacesRequest,
) (*reseaupb.GetPlacesResponse, error) {
	codePostal := strings.TrimSpace(req.GetCodePostal())
	if len(codePostal) != 5 {
		return nil, status.Error(codes.InvalidArgument, "code postal invalide")
	}

	places, err := s.repository.FindByPostalCode(ctx, codePostal)
	if err != nil {
		return nil, status.Error(codes.Internal, "recherche des lieux impossible")
	}

	response := &reseaupb.GetPlacesResponse{Places: make([]*reseaupb.Place, 0, len(places))}
	for _, place := range places {
		response.Places = append(response.Places, toProtoPlace(place))
	}

	return response, nil
}

func toProtoPlace(place models.Place) *reseaupb.Place {
	return &reseaupb.Place{
		Id:          place.ID.Hex(),
		Titre:       place.Titre,
		Categorie:   place.Categorie,
		Rue:         place.Rue,
		CodePostal:  place.CodePostal,
		Ville:       place.Ville,
		Departement: place.Departement,
		Longitude:   place.Position.Longitude,
		Latitude:    place.Position.Latitude,
	}
}
