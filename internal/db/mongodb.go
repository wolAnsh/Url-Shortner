package db

import (
	"context"
	"fmt"
	"time"

	"github.com/wolAnsh/Url-Shortner/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	client *mongo.Client
}

func NewMongoDB() *MongoDB {
	return &MongoDB{}
}

func (m *MongoDB) Init(collectionName string) (*mongo.Collection, error) {
	env := config.ReturnEnv()

	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(connectCtx, options.Client().ApplyURI(env.MongoURL))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	if err = client.Ping(connectCtx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	m.client = client
	collection := client.Database(env.DbName).Collection(collectionName)

	// Create unique index on short_id
	uniqueIndexModel := mongo.IndexModel{
		Keys: bson.M{
			"short_id": 1,
		},
		Options: options.Index().SetUnique(true),
	}

	// Create TTL index on createdAt (5 years retention)
	ttlIndexModel := mongo.IndexModel{
		Keys: bson.M{
			"createdAt": 1,
		},
		Options: options.Index().SetExpireAfterSeconds(157_800_000),
	}

	indexCtx, indexCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer indexCancel()

	if _, err = collection.Indexes().CreateOne(indexCtx, uniqueIndexModel); err != nil {
		return nil, fmt.Errorf("failed to create unique index on short_id: %w", err)
	}

	if _, err = collection.Indexes().CreateOne(indexCtx, ttlIndexModel); err != nil {
		return nil, fmt.Errorf("failed to create TTL index on createdAt: %w", err)
	}

	return collection, nil
}

func (m *MongoDB) Disconnect(ctx context.Context) error {
	if m.client == nil {
		return nil
	}
	return m.client.Disconnect(ctx)
}
