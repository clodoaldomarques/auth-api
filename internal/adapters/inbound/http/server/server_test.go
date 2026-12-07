package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/auth"
	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/server"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

type fakeTokenUseCase struct{}

func (fakeTokenUseCase) IssueToken(context.Context, string, string) (ports.TokenResult, error) {
	return ports.TokenResult{}, nil
}

type fakeHealth struct{ err error }

func (f fakeHealth) Health(context.Context) error { return f.err }

func newServer(health ports.HealthChecker) *server.Server {
	return server.New(auth.New(fakeTokenUseCase{}), health)
}

func TestLiveness(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer(fakeHealth{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/live", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestReadiness(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "ready", want: http.StatusOK},
		{name: "dependency down", err: errors.New("dynamo down"), want: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newServer(fakeHealth{err: tt.err}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestTokenRouteIsRegistered(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/token", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")

	newServer(fakeHealth{}).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUnknownRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer(fakeHealth{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/token", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
