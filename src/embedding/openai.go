package embedding

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

// OpenAIClient represents an OpenAI API client for generating embeddings
type OpenAIClient struct {
	client *openai.Client
	model  openai.EmbeddingModel
}

// NewOpenAIClient creates a new OpenAI client
func NewOpenAIClient(apiKey string) *OpenAIClient {
	client := openai.NewClient(apiKey)
	return &OpenAIClient{
		client: client,
		model:  openai.AdaEmbeddingV2,
	}
}

// CreateEmbedding generates an embedding for the given text
func (o *OpenAIClient) CreateEmbedding(ctx context.Context, text string) ([]float32, error) {
	resp, err := o.client.CreateEmbeddings(
		ctx,
		openai.EmbeddingRequest{
			Input: []string{text},
			Model: o.model,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding: %v", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned from OpenAI")
	}

	return resp.Data[0].Embedding, nil
}

// HealthCheck checks if OpenAI API is accessible
func (o *OpenAIClient) HealthCheck(ctx context.Context) bool {
	// Try to create a simple embedding as a health check
	_, err := o.CreateEmbedding(ctx, "health check")
	return err == nil
}
