package conference

import (
	"context"
	"fmt"
	"math/rand"
)

type ConferenceService interface {
	CreateLink(ctx context.Context, slotID string) (string, error)
}

type MockConferenceService struct{}

func (s *MockConferenceService) CreateLink(ctx context.Context, slotID string) (string, error) {
	if rand.Float32() < 0.1 {
		return "", fmt.Errorf("external conference service is temporarily unavailable")
	}
	
	return fmt.Sprintf("https://meet.google.com/%s", slotID[:10]), nil
}
