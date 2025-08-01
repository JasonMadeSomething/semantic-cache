package utils

import (
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	// Test identical vectors
	a1 := []float32{1.0, 2.0, 3.0}
	b1 := []float32{1.0, 2.0, 3.0}
	result1 := CosineSimilarity(a1, b1)
	if result1 < 0.999 || result1 > 1.001 {
		t.Errorf("CosineSimilarity(identical) = %v, want 1.0", result1)
	}

	// Test orthogonal vectors
	a2 := []float32{1.0, 0.0, 0.0}
	b2 := []float32{0.0, 1.0, 0.0}
	result2 := CosineSimilarity(a2, b2)
	if result2 < -0.001 || result2 > 0.001 {
		t.Errorf("CosineSimilarity(orthogonal) = %v, want 0.0", result2)
	}

	// Test opposite vectors
	a3 := []float32{1.0, 2.0, 3.0}
	b3 := []float32{-1.0, -2.0, -3.0}
	result3 := CosineSimilarity(a3, b3)
	if result3 < -1.001 || result3 > -0.999 {
		t.Errorf("CosineSimilarity(opposite) = %v, want -1.0", result3)
	}

	// Test different length vectors
	a4 := []float32{1.0, 2.0, 3.0}
	b4 := []float32{1.0, 2.0}
	result4 := CosineSimilarity(a4, b4)
	if result4 != 0.0 {
		t.Errorf("CosineSimilarity(different lengths) = %v, want 0.0", result4)
	}

	// Test zero vector
	a5 := []float32{0.0, 0.0, 0.0}
	b5 := []float32{1.0, 2.0, 3.0}
	result5 := CosineSimilarity(a5, b5)
	if result5 != 0.0 {
		t.Errorf("CosineSimilarity(zero vector) = %v, want 0.0", result5)
	}
}

func TestGenerateSectorKey(t *testing.T) {
	// Test positive values
	embedding1 := []float32{0.5, 0.7, 0.2, 0.9}
	result1 := GenerateSectorKey(embedding1, 3)
	expected1 := "+++"
	if result1 != expected1 {
		t.Errorf("GenerateSectorKey(positive) = %v, want %v", result1, expected1)
	}

	// Test mixed values
	embedding2 := []float32{-0.5, 0.7, -0.2, 0.9}
	result2 := GenerateSectorKey(embedding2, 4)
	expected2 := "++--"
	if result2 != expected2 {
		t.Errorf("GenerateSectorKey(mixed) = %v, want %v", result2, expected2)
	}

	// Test all negative values
	embedding3 := []float32{-0.5, -0.7, -0.2, -0.9}
	result3 := GenerateSectorKey(embedding3, 2)
	expected3 := "--"
	if result3 != expected3 {
		t.Errorf("GenerateSectorKey(negative) = %v, want %v", result3, expected3)
	}

	// Test invalid top dimensions (should default to embedding length)
	embedding4 := []float32{0.5, 0.7, 0.2, 0.9}
	result4 := GenerateSectorKey(embedding4, 0)
	if len(result4) != len(embedding4) {
		t.Errorf("GenerateSectorKey(invalid dims) length = %v, want %v", len(result4), len(embedding4))
	}

	// Test top dimensions exceeds embedding size
	embedding5 := []float32{0.5, 0.7, 0.2, 0.9}
	result5 := GenerateSectorKey(embedding5, 10)
	if len(result5) != len(embedding5) {
		t.Errorf("GenerateSectorKey(exceeds dims) length = %v, want %v", len(result5), len(embedding5))
	}
}

func TestGetAdjacentSectorKeys(t *testing.T) {
	// Test simple key
	sectorKey1 := "++"
	result1 := GetAdjacentSectorKeys(sectorKey1)
	expected1 := []string{"-+", "+-"}
	if len(result1) != len(expected1) {
		t.Errorf("GetAdjacentSectorKeys(simple) length = %v, want %v", len(result1), len(expected1))
	}
	for _, expected := range expected1 {
		found := false
		for _, actual := range result1 {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GetAdjacentSectorKeys(simple) missing expected key %v", expected)
		}
	}

	// Test all positive key
	sectorKey2 := "+++"
	result2 := GetAdjacentSectorKeys(sectorKey2)
	expected2 := []string{"-++", "+-+", "++-"}
	if len(result2) != len(expected2) {
		t.Errorf("GetAdjacentSectorKeys(positive) length = %v, want %v", len(result2), len(expected2))
	}
	for _, expected := range expected2 {
		found := false
		for _, actual := range result2 {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GetAdjacentSectorKeys(positive) missing expected key %v", expected)
		}
	}
}

func TestValidateSectorKey(t *testing.T) {
	// Test valid key
	validKey := "+-+-"
	err1 := ValidateSectorKey(validKey)
	if err1 != nil {
		t.Errorf("ValidateSectorKey(valid) error = %v, want nil", err1)
	}

	// Test invalid key
	invalidKey := "+-+x"
	err2 := ValidateSectorKey(invalidKey)
	if err2 == nil {
		t.Errorf("ValidateSectorKey(invalid) error = nil, want error")
	}

	// Test empty key
	emptyKey := ""
	err3 := ValidateSectorKey(emptyKey)
	if err3 != nil {
		t.Errorf("ValidateSectorKey(empty) error = %v, want nil", err3)
	}
}
