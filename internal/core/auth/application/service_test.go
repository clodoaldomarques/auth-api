package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/application"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	tenant domain.Tenant
	err    error
}

func (f fakeRepo) FindByClientID(_ context.Context, _ string) (domain.Tenant, error) {
	return f.tenant, f.err
}

func (f fakeRepo) Health(_ context.Context) error { return nil }

type fakeIssuer struct {
	calls  int
	tenant domain.Tenant
	ttl    time.Duration
	token  string
	err    error
}

func (f *fakeIssuer) Issue(tenant domain.Tenant, ttl time.Duration) (ports.IssuedToken, error) {
	f.calls++
	f.tenant = tenant
	f.ttl = ttl
	if f.err != nil {
		return ports.IssuedToken{}, f.err
	}
	return ports.IssuedToken{Value: f.token, ExpiresIn: int64(ttl.Seconds())}, nil
}

func hash(t *testing.T, secret string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.MinCost)
	require.NoError(t, err)
	return string(h)
}

func TestIssueToken_Success(t *testing.T) {
	issuer := &fakeIssuer{token: "signed"}
	svc := application.New(fakeRepo{tenant: domain.Tenant{
		ClientID:   "demo-client",
		OrgID:      "TN-12345678",
		SecretHash: hash(t, "demo-secret"),
		Active:     true,
	}}, issuer, time.Hour)

	result, err := svc.IssueToken(context.Background(), " demo-client ", "demo-secret")

	require.NoError(t, err)
	assert.Equal(t, "signed", result.AccessToken)
	assert.Equal(t, "Bearer", result.TokenType)
	assert.Equal(t, int64(3600), result.ExpiresIn)
	assert.Equal(t, "TN-12345678", result.OrgID)
	assert.Equal(t, 1, issuer.calls)
	assert.Equal(t, "TN-12345678", issuer.tenant.OrgID)
	assert.Equal(t, time.Hour, issuer.ttl)
}

func TestIssueToken_InvalidCredentials(t *testing.T) {
	tests := []struct {
		name   string
		repo   fakeRepo
		secret string
	}{
		{
			name:   "unknown client",
			repo:   fakeRepo{err: domain.ErrTenantNotFound},
			secret: "demo-secret",
		},
		{
			name: "inactive tenant",
			repo: fakeRepo{tenant: domain.Tenant{
				ClientID: "c", OrgID: "TN-1", SecretHash: "x", Active: false,
			}},
			secret: "demo-secret",
		},
		{
			name: "tenant without org",
			repo: fakeRepo{tenant: domain.Tenant{
				ClientID: "c", OrgID: "", SecretHash: "x", Active: true,
			}},
			secret: "demo-secret",
		},
		{
			name: "wrong secret",
			repo: fakeRepo{tenant: domain.Tenant{
				ClientID: "c", OrgID: "TN-1", SecretHash: "not-a-hash", Active: true,
			}},
			secret: "wrong",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issuer := &fakeIssuer{token: "signed"}
			svc := application.New(tt.repo, issuer, time.Hour)

			_, err := svc.IssueToken(context.Background(), "c", tt.secret)

			assert.ErrorIs(t, err, domain.TokenError)
			assert.Equal(t, 0, issuer.calls)
		})
	}
}

func TestIssueToken_PropagatesRepositoryError(t *testing.T) {
	boom := errors.New("dynamo down")
	svc := application.New(fakeRepo{err: boom}, &fakeIssuer{}, time.Hour)

	_, err := svc.IssueToken(context.Background(), "c", "s")

	assert.ErrorIs(t, err, boom)
}

func TestIssueToken_PropagatesIssuerError(t *testing.T) {
	boom := errors.New("signing failed")
	svc := application.New(fakeRepo{tenant: domain.Tenant{
		ClientID: "c", OrgID: "TN-1", SecretHash: hash(t, "s"), Active: true,
	}}, &fakeIssuer{err: boom}, time.Hour)

	_, err := svc.IssueToken(context.Background(), "c", "s")

	assert.ErrorIs(t, err, boom)
}
