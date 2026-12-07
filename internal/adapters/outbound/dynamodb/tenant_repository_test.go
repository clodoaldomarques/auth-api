package dynamodb

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTenantItemToDomain(t *testing.T) {
	item := tenantItem{
		ClientID:   "demo-client",
		OrgID:      "TN-12345678",
		SecretHash: "$2a$10$hash",
		Active:     true,
		CreatedAt:  "2026-12-07T10:00:00Z",
		UpdatedAt:  "2026-12-07T11:00:00Z",
	}

	got := item.toDomain()

	assert.Equal(t, "demo-client", got.ClientID)
	assert.Equal(t, "TN-12345678", got.OrgID)
	assert.Equal(t, "$2a$10$hash", got.SecretHash)
	assert.True(t, got.Active)
	assert.Equal(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), got.CreatedAt)
	assert.Equal(t, time.Date(2026, 12, 7, 11, 0, 0, 0, time.UTC), got.UpdatedAt)
}
