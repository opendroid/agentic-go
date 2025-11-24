package gensers

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/fx"
)

func TestNewContext(t *testing.T) {
	ctx := NewContext()
	assert.NotNil(t, ctx)
}

func TestNewModel(t *testing.T) {
	// Save current env var
	oldKey := os.Getenv("GOOGLE_API_KEY")
	defer os.Setenv("GOOGLE_API_KEY", oldKey)

	// Set a dummy key for testing
	os.Setenv("GOOGLE_API_KEY", "dummy-key")

	ctx := NewContext()
	model, err := NewModel(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, model)
}

func TestModule(t *testing.T) {
	// Validate the Fx module
	err := fx.ValidateApp(
		Module,
	)
	assert.NoError(t, err)
}
