package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/auth"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

type fakeTokenUseCase struct {
	result ports.TokenResult
	err    error
	calls  int
}

func (f *fakeTokenUseCase) IssueToken(_ context.Context, _, _ string) (ports.TokenResult, error) {
	f.calls++
	return f.result, f.err
}

func serve(uc ports.TokenUseCase, body string) *httptest.ResponseRecorder {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/token", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.POST("/v1/auth/token", auth.New(uc).CreateToken)
	e.ServeHTTP(rec, req)
	return rec
}

func TestCreateToken_Success(t *testing.T) {
	uc := &fakeTokenUseCase{result: ports.TokenResult{
		AccessToken: "signed-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		OrgID:       "TN-12345678",
	}}

	rec := serve(uc, `{"client_id":"demo-client","client_secret":"demo-secret"}`)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{
		"access_token":"signed-token",
		"token_type":"Bearer",
		"expires_in":3600,
		"org_id":"TN-12345678"
	}`, rec.Body.String())
	assert.Equal(t, 1, uc.calls)
}

func TestCreateToken_RejectsMissingFields(t *testing.T) {
	tests := map[string]string{
		"empty body":        `{}`,
		"without secret":    `{"client_id":"demo-client"}`,
		"without client id": `{"client_secret":"demo-secret"}`,
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			uc := &fakeTokenUseCase{}
			rec := serve(uc, body)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Equal(t, 0, uc.calls)
		})
	}
}

func TestCreateToken_RejectsMalformedJSON(t *testing.T) {
	uc := &fakeTokenUseCase{}
	rec := serve(uc, `{`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, 0, uc.calls)
}

func TestCreateToken_InvalidCredentials(t *testing.T) {
	uc := &fakeTokenUseCase{err: domain.TokenError}

	rec := serve(uc, `{"client_id":"demo-client","client_secret":"wrong"}`)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0003","error":"invalid credentials"}`, rec.Body.String())
}

func TestCreateToken_InternalError(t *testing.T) {
	uc := &fakeTokenUseCase{err: errors.New("dynamo down")}

	rec := serve(uc, `{"client_id":"demo-client","client_secret":"demo-secret"}`)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0004","error":"internal error"}`, rec.Body.String())
}
