package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func (db *Database) GetMaps() ([]GameMap, error) {
	collection := db.Client.Database("rrserver").Collection("maps")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var maps []GameMap
	if err = cursor.All(ctx, &maps); err != nil {
		return nil, err
	}
	return maps, nil
}

func (db *Database) GetMapByFilename(filename string) (*GameMap, error) {
	collection := db.Client.Database("rrserver").Collection("maps")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var gameMap GameMap
	err := collection.FindOne(ctx, bson.D{{Key: "MAP_FILENAME", Value: filename}}).Decode(&gameMap)
	if err != nil {
		return nil, err
	}
	return &gameMap, nil
}
