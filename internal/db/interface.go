package db

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

type Database interface {
	Init(collectionName string) (*mongo.Collection, error)
	Disconnect(ctx context.Context) error
}
