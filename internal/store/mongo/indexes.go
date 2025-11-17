package mongo

import (
	"context"
	"os"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func EnsureIndexes(db *mongo.Client) error {
	var dbName string
	dbName = os.Getenv("MONGODB_NAME")
	if dbName == "" {
		dbName = "menu_parser"
	}

	// menus: restaurant_id, products.ext_id
	menus := db.Database(dbName).Collection("menus")
	_, err := menus.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "restaurant_id", Value: 1}}},
		{Keys: bson.D{{Key: "products.ext_id", Value: 1}}},
	})
	if err != nil {
		return err
	}

	// parsing_tasks: _id, status, created_at
	tasks := db.Database(dbName).Collection("parsing_tasks")
	_, err = tasks.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "_id", Value: 1}}},
		{Keys: bson.D{{Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	})
	if err != nil {
		return err
	}

	// product_status_audit: product_id, timestamp
	audit := db.Database(dbName).Collection("product_status_audit")
	_, err = audit.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "product_id", Value: 1}}},
		{Keys: bson.D{{Key: "timestamp", Value: -1}}},
	})
	if err != nil {
		return err
	}

	return nil
}
