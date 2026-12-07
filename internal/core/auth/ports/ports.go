package ports

import (
	"context"
	"time"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
)

// TokenUseCase is the driving port exposed by the HTTP adapter.
type TokenUseCase interface {
	IssueToken(ctx context.Context, clientID, secret string) (TokenResult, error)
}

// TokenResult is the successful response of the token endpoint.
type TokenResult struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	OrgID       string
}

// TenantRepository is the driven port for the tenant registry.
type TenantRepository interface {
	FindByClientID(ctx context.Context, clientID string) (domain.Tenant, error)
	Health(ctx context.Context) error
}

// TokenIssuer signs access tokens. The issuer claim must be the tenant org id:
// Kong's jwt plugin matches the consumer by `iss`.
type TokenIssuer interface {
	Issue(tenant domain.Tenant, ttl time.Duration) (IssuedToken, error)
}

// IssuedToken is the signed token and its lifetime in seconds.
type IssuedToken struct {
	Value     string
	ExpiresIn int64
}

// HealthChecker is used by the readiness endpoint.
type HealthChecker interface {
	Health(ctx context.Context) error
}
