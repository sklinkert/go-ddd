package entities

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewSeller(t *testing.T) {
	seller, err := NewSeller("Example Seller")
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err)
	}

	if seller.Name != "Example Seller" {
		t.Errorf("Expected seller name to be 'Example Seller', but got %s", seller.Name)
	}

	if seller.Id == (uuid.UUID{}) {
		t.Error("Expected seller Id to be set, but got zero value")
	}
}

func TestNewSeller_InvalidReturnsNil(t *testing.T) {
	seller, err := NewSeller("")
	if !errors.Is(err, ErrValidation) {
		t.Errorf("Expected ErrValidation, but got %v", err)
	}
	if seller != nil {
		t.Error("Expected nil seller on validation error")
	}
}
