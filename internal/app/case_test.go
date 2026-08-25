package app

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/bleachcl/internal/config"
	"github.com/lacsar712/bleachcl/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	err = a.ValidateCloDrift(context.Background(), 25.0)
	if err == nil {
		t.Fatal("expected moisture drift violation")
	}
	if !errors.Is(err, model.ErrCloDrift) {
		t.Fatalf("expected ErrCloDrift, got %v", err)
	}
}
