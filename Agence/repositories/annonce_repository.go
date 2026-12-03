package repositories

import (
	"context"
	"regexp"

	"example.com/Gironde_API_G5/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// contient les méthodes pour interagir avec la collection "annonces" dans la base de données MongoDB.
type AnnonceRepository struct {
	collection *mongo.Collection
}

// constructeur qui permet de créer une nouvelle instance de AnnonceRepository.
// db : instance de la base de données MongoDB.
// retourne une instance de AnnonceRepository.
func NewAnnonceRepository(db *mongo.Database) *AnnonceRepository {
	return &AnnonceRepository{
		collection: db.Collection("annonces"),
	}
}

// méthode pour créer une nouvelle annonce dans la collection "annonces".
// ctx : contexte d'exécution.
// annonce : instance de models.Annonce à insérer.
// retourne une erreur si l'insertion échoue.
func (r *AnnonceRepository) CreateAnnonce(
	ctx context.Context,
	annonce *models.Annonce,
) error {
	_, err := r.collection.InsertOne(ctx, annonce)
	return err
}

func (r *AnnonceRepository) GetAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
) (*models.Annonce, error) {

	var annonce models.Annonce

	err := r.collection.FindOne(
		ctx,
		bson.M{"_id": id},
	).Decode(&annonce)

	if err != nil {
		return nil, err
	}

	return &annonce, nil
}

func (r *AnnonceRepository) UpdateAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
	modifications bson.M,
) (bool, error) {

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": modifications},
	)

	if err != nil {
		return false, err
	}

	return result.MatchedCount > 0, nil
}

func (r *AnnonceRepository) DeleteAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
) (bool, error) {

	result, err := r.collection.DeleteOne(
		ctx,
		bson.M{"_id": id},
	)

	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (r *AnnonceRepository) GetAnnoncesPaginated(
	ctx context.Context,
	page int64,
	limit int64,
	ville string,
	priMax int64,
	surfaceMin float64,
) ([]models.Annonce, error) {

	skip := (page - 1) * limit

	// Construire le filtre MongoDB
	filtre := bson.M{}

	if ville != "" {
		filtre["ville"] = bson.M{
			"$regex":   "^" + regexp.QuoteMeta(ville) + "$",
			"$options": "i",
		}
	}

	if priMax > 0 {
		filtre["prix"] = bson.M{
			"$lte": priMax,
		}
	}

	if surfaceMin > 0 {
		filtre["surface"] = bson.M{
			"$gte": surfaceMin,
		}
	}

	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "_id", Value: 1}})

	cursor, err := r.collection.Find(
		ctx,
		filtre,
		opts,
	)

	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var annonces []models.Annonce

	if err := cursor.All(ctx, &annonces); err != nil {
		return nil, err
	}

	return annonces, nil
}

func (r *AnnonceRepository) GetAllAnnonces(
	ctx context.Context,
) ([]models.Annonce, error) {

	opts := options.Find().
		SetSort(bson.D{{Key: "_id", Value: 1}})

	cursor, err := r.collection.Find(
		ctx,
		bson.M{},
		opts,
	)

	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	annonces := []models.Annonce{}

	if err := cursor.All(ctx, &annonces); err != nil {
		return nil, err
	}

	return annonces, nil
}

func (r *AnnonceRepository) ExistsByReference(
	ctx context.Context,
	reference string,
) (bool, error) {

	count, err := r.collection.CountDocuments(
		ctx,
		bson.M{"reference": reference},
	)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
