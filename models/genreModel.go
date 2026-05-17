package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Genre struct {
	GenreID   bson.ObjectID `bson:"genre_id" json:"id" validate:"required"`
	GenreName string        `bson:"genre_name" json:"name" validate:"required, min=2,max=100"`
}
