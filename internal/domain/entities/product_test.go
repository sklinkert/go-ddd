package entities

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewProduct(t *testing.T) {
	seller, err := NewSeller("Example Seller")
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}
	validatedSeller, err := NewValidatedSeller(seller)
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}

	price, err := NewMoney(1000, USD)
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}

	product, err := NewProduct("Example Product", price, *validatedSeller)
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}

	if product.Name != "Example Product" {
		t.Errorf("Expected product name to be 'Example Product', but got %s", product.Name)
	}

	if product.Price != price {
		t.Errorf("Expected product price to be %s, but got %s", price, product.Price)
	}

	if product.SellerId != validatedSeller.Id {
		t.Errorf("Expected product seller id to be %s, but got %s", validatedSeller.Id, product.SellerId)
	}

	if product.Id == (uuid.UUID{}) {
		t.Error("Expected product Id to be set, but got zero value")
	}
}

func TestNewProduct_InvalidReturnsNil(t *testing.T) {
	seller, err := NewSeller("Example Seller")
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}
	validatedSeller, err := NewValidatedSeller(seller)
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}
	price, err := NewMoney(1000, USD)
	if err != nil {
		t.Fatalf("Expected no error, but got %s", err.Error())
	}

	tests := []struct {
		name  string
		pname string
		price Money
	}{
		{"empty name", "", price},
		{"zero price", "Example Product", Money{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct(tt.pname, tt.price, *validatedSeller)
			if !errors.Is(err, ErrValidation) {
				t.Errorf("Expected ErrValidation, but got %v", err)
			}
			if product != nil {
				t.Error("Expected nil product on validation error")
			}
		})
	}
}
