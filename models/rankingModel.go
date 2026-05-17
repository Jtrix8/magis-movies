package models

import ()

type Ranking struct {
	RankingValue int    `bson: "ranking_value" json:"ranking_value" validate:"required"`
	RankingName  string `bson: "ranking_name" json:"ranking_name" validate:"oneof=Excellent Good Average Poor Terrible"`
}