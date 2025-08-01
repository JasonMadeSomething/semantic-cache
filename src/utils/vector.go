package utils

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// CosineSimilarity calculates the cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct float64
	var normA float64
	var normB float64

	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i] * b[i])
		normA += float64(a[i] * a[i])
		normB += float64(b[i] * b[i])
	}

	// Avoid division by zero
	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// GenerateSectorKey creates a sector key from an embedding by taking the signs of top N dimensions
func GenerateSectorKey(embedding []float32, topDimensions int) string {
	if topDimensions <= 0 {
		topDimensions = 8 // Default value
	}
	// Ensure topDimensions doesn't exceed the embedding length
	if topDimensions > len(embedding) {
		topDimensions = len(embedding)
	}

	// Create a slice of dimension indices sorted by absolute magnitude
	type dimensionValue struct {
		Index int
		Value float32
	}

	dimensions := make([]dimensionValue, len(embedding))
	for i, val := range embedding {
		dimensions[i] = dimensionValue{Index: i, Value: float32(math.Abs(float64(val)))}
	}

	// Sort dimensions by absolute value (descending)
	sort.Slice(dimensions, func(i, j int) bool {
		return dimensions[i].Value > dimensions[j].Value
	})

	// Take the top N dimensions and create a key based on their signs
	var sectorKey strings.Builder
	for i := 0; i < topDimensions; i++ {
		idx := dimensions[i].Index
		if embedding[idx] >= 0 {
			sectorKey.WriteString("+")
		} else {
			sectorKey.WriteString("-")
		}
	}

	return sectorKey.String()
}

// GetAdjacentSectorKeys generates all sector keys that differ by 1 bit (Hamming distance of 1)
func GetAdjacentSectorKeys(sectorKey string) []string {
	adjacentKeys := make([]string, 0, len(sectorKey))

	for i := 0; i < len(sectorKey); i++ {
		var newKey strings.Builder
		newKey.WriteString(sectorKey[:i])

		// Flip the bit at position i
		if sectorKey[i] == '+' {
			newKey.WriteString("-")
		} else {
			newKey.WriteString("+")
		}

		newKey.WriteString(sectorKey[i+1:])
		adjacentKeys = append(adjacentKeys, newKey.String())
	}

	return adjacentKeys
}

// GetAllSectorKeys returns the original sector key and all adjacent sector keys
func GetAllSectorKeys(sectorKey string) []string {
	adjacentKeys := GetAdjacentSectorKeys(sectorKey)
	allKeys := append([]string{sectorKey}, adjacentKeys...)
	return allKeys
}

// ValidateSectorKey checks if a sector key is valid (contains only + and - characters)
func ValidateSectorKey(sectorKey string) error {
	for _, char := range sectorKey {
		if char != '+' && char != '-' {
			return fmt.Errorf("invalid sector key: must contain only + and - characters")
		}
	}
	return nil
}
