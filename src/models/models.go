package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CacheRequest represents the incoming request to the cache API
// The service supports two main use cases:
// 1. Cache Lookup: Client provides text and source_system to find semantically similar cached responses
// 2. Cache Storage: Client provides text, source_system, and response to explicitly store a new entry
//
// In both cases, the input is always stored in the cache (with or without a response) to build
// out the cache for future semantic matches. This helps improve the cache over time.
type CacheRequest struct {
	Text          string `json:"text" binding:"required"`
	SourceSystem  string `json:"source_system" binding:"required"`
	AllowFallback bool   `json:"allow_fallback,omitempty"`
	Response      string `json:"response,omitempty"` // Optional response to store with this input
}

// CacheResponse represents the response from the cache API
type CacheResponse struct {
	Cached    bool   `json:"cached"`
	Response  string `json:"response,omitempty"`
	SectorKey string `json:"sector_key,omitempty"`
	Similarity float64 `json:"similarity,omitempty"`
}

// CacheEntry represents a document stored in MongoDB
type CacheEntry struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Text        string             `bson:"text"`
	SourceSystem string            `bson:"source_system"`
	Embedding   []float32          `bson:"embedding"`
	SectorKey   string             `bson:"sector_key"`
	Response    string             `bson:"response,omitempty"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string `json:"status"`
	MongoDB   bool   `json:"mongodb"`
	OpenAI    bool   `json:"openai"`
	Timestamp string `json:"timestamp"`
}
