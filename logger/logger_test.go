package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/fx"
)

func TestNew(t *testing.T) {
	logger, err := New()
	assert.NoError(t, err)
	assert.NotNil(t, logger)
}

func TestModule(t *testing.T) {
	err := fx.ValidateApp(
		Module,
	)
	assert.NoError(t, err)
}
