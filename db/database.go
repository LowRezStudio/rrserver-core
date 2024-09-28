package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Mongo *Database

type Database struct {
	Client *mongo.Client
}

func NewDatabase() (*Database, error) {
	c, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"), options.Client().SetServerSelectionTimeout(5*time.Second))
	if err != nil {
		return nil, err
	}

	if err = c.Ping(context.Background(), nil); err != nil {
		return nil, err
	}

	return &Database{Client: c}, nil
}

func Init() error {
	db, err := NewDatabase()
	if err != nil {
		return err
	}

	Mongo = db
	return nil
}

func (db *Database) Close() {
	db.Client.Disconnect(context.Background())
}

func (db *Database) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return db.Client.Ping(ctx, nil)
}
