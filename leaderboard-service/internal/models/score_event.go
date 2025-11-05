package models

type ScoreEvent struct {
	UserID string `json:"userId"`
	GameID string `json:"gameId"`
	Delta float64 `json:"scoreDelta"`
}