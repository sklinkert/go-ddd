package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Seller struct {
	Id        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Name      string
}

func NewSeller(name string) *Seller {
	return &Seller{
		Id:        uuid.Must(uuid.NewV7()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}
}

func (s *Seller) validate() error {
	if s.Name == "" {
		return fmt.Errorf("%w: name must not be empty", ErrValidation)
	}
	if s.CreatedAt.After(s.UpdatedAt) {
		return fmt.Errorf("%w: created_at must be before updated_at", ErrValidation)
	}

	return nil
}

// UpdateName leaves s untouched if the new name is invalid.
func (s *Seller) UpdateName(name string) error {
	updated := *s
	updated.Name = name
	updated.UpdatedAt = time.Now()
	if err := updated.validate(); err != nil {
		return err
	}

	*s = updated
	return nil
}
