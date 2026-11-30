package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Document struct {
	ShortID   int64     `bson:"short_id" json:"short_id"`
	Short     string    `bson:"short" json:"short"`
	Original  string    `bson:"original" json:"original"`
	CreatedAt time.Time `bson:"createdAt" json:"created_at"`
}

type URLRepository struct {
	collection *mongo.Collection
}

func NewURLRepository(collection *mongo.Collection) *URLRepository {
	return &URLRepository{collection: collection}
}

func (r *URLRepository) GetLastShortValue(ctx context.Context) (int64, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "short_id", Value: -1}})
	var result struct {
		ShortID int64 `bson:"short_id"`
	}
	err := r.collection.FindOne(ctx, bson.D{}, opts).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return 0, nil
		}
		return 0, err
	}
	return result.ShortID, nil
}

func (r *URLRepository) InsertDocument(ctx context.Context, data bson.D) (*Document, error) {
	res, err := r.collection.InsertOne(ctx, data)
	if err != nil {
		return nil, err
	}

	var insertedDoc Document
	err = r.collection.FindOne(ctx, bson.M{"_id": res.InsertedID}).Decode(&insertedDoc)
	if err != nil {
		return nil, err
	}

	return &insertedDoc, nil
}

func (r *URLRepository) GetDocument(ctx context.Context, filter bson.D) (*Document, error) {
	var result Document
	err := r.collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *URLRepository) FindByOriginal(ctx context.Context, original string) (*Document, error) {
	var result Document
	err := r.collection.FindOne(ctx, bson.D{{Key: "original", Value: original}}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}
