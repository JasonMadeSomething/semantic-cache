package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"semantic-cache/src/models"
)

// MongoDB represents a MongoDB client connection
type MongoDB struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(uri, database, collection string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %v", err)
	}

	// Ping the database to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %v", err)
	}

	db := client.Database(database)
	coll := db.Collection(collection)

	// Create indexes for faster queries
	indexModels := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "source_system", Value: 1},
				{Key: "sector_key", Value: 1},
			},
			Options: options.Index().SetBackground(true),
		},
		{
			Keys:    bson.D{{Key: "created_at", Value: 1}},
			Options: options.Index().SetBackground(true),
		},
	}

	_, err = coll.Indexes().CreateMany(ctx, indexModels)
	if err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	}

	return &MongoDB{
		client:     client,
		database:   db,
		collection: coll,
	}, nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// HealthCheck checks if MongoDB is healthy
func (m *MongoDB) HealthCheck(ctx context.Context) bool {
	err := m.client.Ping(ctx, readpref.Primary())
	return err == nil
}

// FindSimilarEntries finds entries with matching sector keys and source system
func (m *MongoDB) FindSimilarEntries(ctx context.Context, sourceSystem string, sectorKeys []string) ([]models.CacheEntry, error) {
	filter := bson.M{
		"source_system": sourceSystem,
		"sector_key":    bson.M{"$in": sectorKeys},
	}

	cursor, err := m.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query MongoDB: %v", err)
	}
	defer cursor.Close(ctx)

	var entries []models.CacheEntry
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("failed to decode MongoDB results: %v", err)
	}

	return entries, nil
}

// SaveEntry saves a cache entry to MongoDB
func (m *MongoDB) SaveEntry(ctx context.Context, entry models.CacheEntry) error {
	entry.CreatedAt = time.Now()
	entry.UpdatedAt = time.Now()

	_, err := m.collection.InsertOne(ctx, entry)
	if err != nil {
		return fmt.Errorf("failed to save entry to MongoDB: %v", err)
	}

	return nil
}

// UpdateEntry updates an existing cache entry in MongoDB
func (m *MongoDB) UpdateEntry(ctx context.Context, id primitive.ObjectID, response string) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"response":   response,
			"updated_at": time.Now(),
		},
	}

	_, err := m.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update entry in MongoDB: %v", err)
	}

	return nil
}

// FindExactMatch finds an entry with exact matching text and source_system
func (m *MongoDB) FindExactMatch(ctx context.Context, text, sourceSystem string) (*models.CacheEntry, error) {
	filter := bson.M{
		"text":         text,
		"source_system": sourceSystem,
	}

	var entry models.CacheEntry
	err := m.collection.FindOne(ctx, filter).Decode(&entry)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // No match found, not an error
		}
		return nil, fmt.Errorf("failed to find exact match in MongoDB: %v", err)
	}

	return &entry, nil
}
