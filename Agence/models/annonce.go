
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
}


type AnnonceUpdate struct {
    Titre       *string  `json:"titre"`
    Description *string  `json:"description"`
    Ville       *string  `json:"ville"`
    CodePostal  *string  `json:"code_postal"`
    Prix        *int64   `json:"prix"`
    Surface     *float64 `json:"surface"`
}
