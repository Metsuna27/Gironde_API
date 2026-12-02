package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Annonce struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Reference   string        `bson:"reference" json:"reference"`
	Titre       string        `bson:"titre" json:"titre"`
	Description string        `bson:"description" json:"description"`
	Ville       string        `bson:"ville" json:"ville"`
	CodePostal  string        `bson:"code_postal" json:"code_postal"`
	Prix        int64         `bson:"prix" json:"prix"`
	Surface     float64       `bson:"surface" json:"surface"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
	Lieux       []Place       `bson:"-" json:"lieux,omitempty"`
}

type AnnonceUpdate struct {
	Titre       *string  `json:"titre"`
	Description *string  `json:"description"`
	Ville       *string  `json:"ville"`
	CodePostal  *string  `json:"code_postal"`
	Prix        *int64   `json:"prix"`
	Surface     *float64 `json:"surface"`
}

// Place est une information publique fournie par le serveur Réseau via gRPC.
// Elle ne fait pas partie de la collection MongoDB des annonces.
type Place struct {
	ID          string  `json:"id"`
	Titre       string  `json:"titre"`
	Categorie   string  `json:"categorie"`
	Rue         string  `json:"rue"`
	CodePostal  string  `json:"code_postal"`
	Ville       string  `json:"ville"`
	Departement string  `json:"departement"`
	Longitude   float64 `json:"longitude"`
	Latitude    float64 `json:"latitude"`
}
