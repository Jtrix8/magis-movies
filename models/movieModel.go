package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Movie struct {
	ID          bson.ObjectID `bson:"id" json:"id"`
	ImdbID      string        `bson:"imdb_id" json:"imdb_id`
	Title       string        `bson:"title" json:"title" validate:"required"`
	Description string        `bson:"description" json:"description" validate:"required,min=2,max=500"`
	ReleaseYear int           `bson:"release_year" json:"release_year" validate:"required,url"`
	PosterPath  string        `bson:"poster_path" json:"poster_path" validate:"required"`
	YoutubeID   string        `bson:"youtube_id" json:"youtube_id" validate:"required"`
	Genres      []Genre       `bson:"genres" json:"genres" validate:"required,dive"`
	AdminReview string        `bson:"admin_review" json:"admin_review" validate:"required"`
	Ranking     Ranking	   	  `bson:"ranking" json:"ranking" validate:"required"`
}
