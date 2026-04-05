package jwt

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestJWTManager(t *testing.T) {
	secret := "test-secret"
	mgr := NewJWTManager(secret)
	userID := "user-123"
	role := "admin"

	token, err := mgr.GenerateToken(userID, role)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}
