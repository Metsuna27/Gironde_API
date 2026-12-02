package models

import "go.mongodb.org/mongo-driver/v2/bson"

// Place est une donnée publique importée pour la Gironde, jamais une annonce.
type Place struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Titre       string        `bson:"titre" json:"titre"`
	Categorie   string        `bson:"categorie" json:"categorie"`
	Rue         string        `bson:"rue" json:"rue"`
	CodePostal  string        `bson:"code_postal" json:"code_postal"`
	Ville       string        `bson:"ville" json:"ville"`
	Departement string        `bson:"departement" json:"departement"`
	Position    Position      `bson:"position" json:"position"`
}

type Position struct {
	Longitude float64 `bson:"lon" json:"lon"`
	Latitude  float64 `bson:"lat" json:"lat"`
}
