package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

// Issuer signs HS256 tokens. Kong's jwt plugin validates the signature with the
// consumer's shared secret and matches the consumer by the `iss` claim, so the
// issuer claim is the tenant org id (also used as the Kong consumer key).
type Issuer struct {
	secret []byte
}

func New(secret string) *Issuer {
	return &Issuer{secret: []byte(secret)}
}

func (i *Issuer) Issue(tenant domain.Tenant, ttl time.Duration) (ports.IssuedToken, error) {
	now := time.Now()

	claims := jwt.MapClaims{
		"iss": tenant.OrgID,
		"sub": tenant.ClientID,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
	if err != nil {
		return ports.IssuedToken{}, err
	}

	return ports.IssuedToken{
		Value:     signed,
		ExpiresIn: int64(ttl.Seconds()),
	}, nil
}
