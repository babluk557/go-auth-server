package utils

import (
	"context"
	"errors"
	"time"

	"go-auth-server/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var timeout = 10 * time.Second

// DB Types
const (
	AuthDB = "auth"
	AppDB  = "app"
)

// GetCollection returns collection based on DB type
func GetCollection(dbType string, collectionName string) (*mongo.Collection, error) {

	switch dbType {

	case AuthDB:
		return config.AuthDB.Collection(collectionName), nil

	case AppDB:
		return config.AppDB.Collection(collectionName), nil

	default:
		return nil, errors.New("invalid db type")
	}
}

// Create document
func CreateDocument(dbType string, collectionName string, document interface{}) (*mongo.InsertOneResult, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	collection, err := GetCollection(dbType, collectionName)

	if err != nil {
		return nil, err
	}

	return collection.InsertOne(ctx, document)
}

// Find one document
func FindOne(dbType string, collectionName string, filter bson.M, result interface{}) error {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	collection, err := GetCollection(dbType, collectionName)
	if err != nil {
		return err
	}

	return collection.FindOne(ctx, filter).Decode(result)
}



// Update document
func UpdateDocument(dbType string, collectionName string, filter bson.M, update bson.M) (*mongo.UpdateResult, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	collection, err := GetCollection(dbType, collectionName)

	if err != nil {
		return nil, err
	}

	return collection.UpdateOne(ctx, filter, update)
}

// Delete document
func DeleteDocument(dbType string, collectionName string, filter bson.M) (*mongo.DeleteResult, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	collection, err := GetCollection(dbType, collectionName)

	if err != nil {
		return nil, err
	}

	return collection.DeleteOne(ctx, filter)
}
