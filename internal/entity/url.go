package entity

import "time"

type URL struct {
	ShortID   int64     `json:"short_id" bson:"short_id"`
	Short     string    `json:"short" bson:"short"`
	Original  string    `json:"original" bson:"original"`
	CreatedAt time.Time `json:"created_at" bson:"createdAt"`
}
