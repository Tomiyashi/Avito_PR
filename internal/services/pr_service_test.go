package services

import (
	"testing"

	"my-pvz-service/internal/models"
)

func TestPickReviewers(t *testing.T) {
	service := NewPRService(nil, nil, nil, nil)

	candidates := []models.User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
		{ID: 3, Name: "Charlie"},
	}

	result := service.pickReviewers(candidates, 2)
	if len(result) != 2 {
		t.Fatalf("expected 2 reviewers, got %d", len(result))
	}

	if result[0].ID != 1 || result[1].ID != 2 {
		t.Fatalf("expected reviewers to keep order, got %+v", result)
	}

	if candidates[0].ID != 1 || candidates[1].ID != 2 || candidates[2].ID != 3 {
		t.Fatalf("expected candidates slice to stay untouched, got %+v", candidates)
	}
}
