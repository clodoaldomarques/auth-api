package domain

import (
	"errors"
	"time"
)

// ErrTenantNotFound is returned by the repository when the client id does not
// exist. The application maps it to the same error as a wrong secret so the
// token endpoint never discloses which part failed.
var ErrTenantNotFound = errors.New("tenant not found")

// TokenError is returned when credentials are invalid or the tenant is
// disabled. Handlers map it to HTTP 401.
var TokenError = errors.New("invalid credentials")

// Tenant is a client allowed to request tokens. SecretHash is a bcrypt hash;
// the plaintext secret is never persisted.
type Tenant struct {
	ClientID   string
	OrgID      string
	SecretHash string
	Active     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Usable reports whether the tenant can authenticate. A tenant without an org
// id would produce a token missing the tenant claim, so it is rejected.
func (t Tenant) Usable() bool {
	return t.Active && t.OrgID != ""
}
