package config

import (
	"os"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	os.Setenv("LISTEN_ADDRESS", ":9090")

	cfg := Load()

	assert.Equal(t, "test-secret", cfg.JWTSecret)
	assert.Equal(t, ":9090", cfg.ListenAddress)
}
