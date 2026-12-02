package repositories

import (
	"context"

	"example.com/Gironde_API_G5/reseau/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PlaceRepository struct {
	collection *mongo.Collection
}

func NewPlaceRepository(db *mongo.Database) *PlaceRepository {
	return &PlaceRepository{collection: db.Collection("places")}
}

func (r *PlaceRepository) FindByPostalCode(ctx context.Context, codePostal string) ([]models.Place, error) {
	cursor, err := r.collection.Find(
		ctx,
		bson.M{"code_postal": codePostal},
		options.Find().SetSort(bson.D{{Key: "categorie", Value: 1}, {Key: "titre", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	places := make([]models.Place, 0)
	if err := cursor.All(ctx, &places); err != nil {
		return nil, err
	}

	return places, nil
}
