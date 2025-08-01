package cache

import (
	"context"
	"fmt"
	"log"

	"semantic-cache/src/db"
	"semantic-cache/src/embedding"
	"semantic-cache/src/models"
	"semantic-cache/src/utils"
)

// Service represents the semantic cache service
type Service struct {
	db          *db.MongoDB
	embedder    *embedding.OpenAIClient
	threshold   float64
	dimensions  int
}

// NewService creates a new cache service
func NewService(db *db.MongoDB, embedder *embedding.OpenAIClient, threshold float64, dimensions int) *Service {
	return &Service{
		db:         db,
		embedder:   embedder,
		threshold:  threshold,
		dimensions: dimensions,
	}
}

// ProcessRequest processes a cache request
func (s *Service) ProcessRequest(ctx context.Context, req models.CacheRequest) (*models.CacheResponse, error) {
	// Generate embedding for the input text
	embedding, err := s.embedder.CreateEmbedding(ctx, req.Text)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %v", err)
	}

	// Generate sector key from the embedding
	sectorKey := utils.GenerateSectorKey(embedding, s.dimensions)

	// Get all sector keys (original + adjacent)
	allSectorKeys := utils.GetAllSectorKeys(sectorKey)

	// Find similar entries in the database
	entries, err := s.db.FindSimilarEntries(ctx, req.SourceSystem, allSectorKeys)
	if err != nil {
		log.Printf("Error finding similar entries: %v", err)
		// Continue with empty entries slice
		entries = []models.CacheEntry{}
	}

	// Find the most similar entry above the threshold
	var bestMatch *models.CacheEntry
	var bestSimilarity float64

	for i := range entries {
		similarity := utils.CosineSimilarity(embedding, entries[i].Embedding)
		if similarity > bestSimilarity && similarity >= s.threshold {
			bestSimilarity = similarity
			bestMatch = &entries[i]
		}
	}

	// Prepare the response
	response := &models.CacheResponse{
		SectorKey: sectorKey,
	}

	// If we found a match, return the cached response
	if bestMatch != nil {
		response.Cached = true
		response.Response = bestMatch.Response
		response.Similarity = bestSimilarity
	} else if !req.AllowFallback {
		// If no match and fallbacks are not allowed, return an error
		return nil, fmt.Errorf("no matching entry found and fallbacks are disabled")
	}

	// Check if we should update an existing entry or create a new one
	if req.Response != "" {
		// If response is provided, check for an exact match to update
		exactMatch, err := s.db.FindExactMatch(ctx, req.Text, req.SourceSystem)
		if err != nil {
			log.Printf("Warning: Failed to check for exact match: %v", err)
			// Continue with creating a new entry
		} else if exactMatch != nil {
			// Update the existing entry with the new response
			if err := s.db.UpdateEntry(ctx, exactMatch.ID, req.Response); err != nil {
				log.Printf("Warning: Failed to update existing entry: %v", err)
				// Continue despite the error
			} else {
				log.Printf("Updated existing cache entry for text '%s' from source '%s'", req.Text, req.SourceSystem)
				return response, nil // Return after successful update
			}
		}
	}

	// Store a new entry in the cache if no exact match was found or update failed
	entry := models.CacheEntry{
		Text:        req.Text,
		SourceSystem: req.SourceSystem,
		Embedding:   embedding,
		SectorKey:   sectorKey,
		Response:    req.Response, // Store the provided response if any
	}

	if err := s.db.SaveEntry(ctx, entry); err != nil {
		log.Printf("Warning: Failed to save entry to cache: %v", err)
		// Continue despite the error
	}

	return response, nil
}

// HealthCheck checks the health of the cache service dependencies
func (s *Service) HealthCheck(ctx context.Context) (bool, bool) {
	mongoHealth := s.db.HealthCheck(ctx)
	openAIHealth := s.embedder.HealthCheck(ctx)
	return mongoHealth, openAIHealth
}
