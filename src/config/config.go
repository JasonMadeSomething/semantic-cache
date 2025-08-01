package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	// MongoDB configuration
	MongoURI       string
	MongoDatabase  string
	MongoCollection string

	// OpenAI configuration
	OpenAIAPIKey string

	// Server configuration
	Port string

	// Cache configuration
	SimilarityThreshold float64
	TopDimensions       int
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Load MongoDB configuration
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	mongoDatabase := getEnv("MONGODB_DATABASE", "semantic_cache")
	mongoCollection := getEnv("MONGODB_COLLECTION", "cache_entries")

	// Load OpenAI configuration
	openAIAPIKey := getEnv("OPENAI_API_KEY", "")
	if openAIAPIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}

	// Load server configuration
	port := getEnv("PORT", "8080")

	// Load cache configuration
	similarityThresholdStr := getEnv("SIMILARITY_THRESHOLD", "0.95")
	similarityThreshold, err := strconv.ParseFloat(similarityThresholdStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid SIMILARITY_THRESHOLD: %v", err)
	}

	topDimensionsStr := getEnv("TOP_DIMENSIONS", "8")
	topDimensions, err := strconv.Atoi(topDimensionsStr)
	if err != nil {
		return nil, fmt.Errorf("invalid TOP_DIMENSIONS: %v", err)
	}

	return &Config{
		MongoURI:           mongoURI,
		MongoDatabase:      mongoDatabase,
		MongoCollection:    mongoCollection,
		OpenAIAPIKey:       openAIAPIKey,
		Port:               port,
		SimilarityThreshold: similarityThreshold,
		TopDimensions:       topDimensions,
	}, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
