package token_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/clodoaldomarques/auth-api/internal/adapters/outbound/token"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
)

func TestIssue(t *testing.T) {
	issuer := token.New("super-secret-demo")

	issued, err := issuer.Issue(domain.Tenant{ClientID: "demo-client", OrgID: "TN-12345678"}, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(3600), issued.ExpiresIn)

	parsed, err := jwt.Parse(issued.Value, func(t *jwt.Token) (any, error) {
		return []byte("super-secret-demo"), nil
	})
	require.NoError(t, err)
	require.True(t, parsed.Valid)

	claims, ok := parsed.Claims.(jwt.MapClaims)
	require.True(t, ok)
	assert.Equal(t, "TN-12345678", claims["iss"])
	assert.Equal(t, "demo-client", claims["sub"])
}

func TestIssue_RejectsAnotherSecret(t *testing.T) {
	issuer := token.New("super-secret-demo")

	issued, err := issuer.Issue(domain.Tenant{ClientID: "c", OrgID: "TN-1"}, time.Hour)
	require.NoError(t, err)

	_, err = jwt.Parse(issued.Value, func(t *jwt.Token) (any, error) {
		return []byte("another-secret"), nil
	})

	assert.Error(t, err)
}
