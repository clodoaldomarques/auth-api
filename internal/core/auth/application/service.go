package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

// Service issues tokens for registered tenants.
type Service struct {
	repo   ports.TenantRepository
	issuer ports.TokenIssuer
	ttl    time.Duration
}

func New(repo ports.TenantRepository, issuer ports.TokenIssuer, ttl time.Duration) *Service {
	return &Service{repo: repo, issuer: issuer, ttl: ttl}
}

// IssueToken validates the client credentials and signs a token. Every failure
// involving lookup, status or secret returns domain.TokenError so the handler
// responds 401 without leaking which step failed.
func (s *Service) IssueToken(ctx context.Context, clientID, secret string) (ports.TokenResult, error) {
	tenant, err := s.repo.FindByClientID(ctx, strings.TrimSpace(clientID))
	if errors.Is(err, domain.ErrTenantNotFound) {
		return ports.TokenResult{}, domain.TokenError
	}
	if err != nil {
		return ports.TokenResult{}, err
	}

	if !tenant.Usable() {
		return ports.TokenResult{}, domain.TokenError
	}

	if err := bcrypt.CompareHashAndPassword([]byte(tenant.SecretHash), []byte(secret)); err != nil {
		return ports.TokenResult{}, domain.TokenError
	}

	issued, err := s.issuer.Issue(tenant, s.ttl)
	if err != nil {
		return ports.TokenResult{}, err
	}

	return ports.TokenResult{
		AccessToken: issued.Value,
		TokenType:   "Bearer",
		ExpiresIn:   issued.ExpiresIn,
		OrgID:       tenant.OrgID,
	}, nil
}
