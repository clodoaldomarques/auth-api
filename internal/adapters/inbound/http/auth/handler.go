package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

// Handler exposes the token endpoint. It only translates HTTP and delegates the
// credential check to the injected use case.
type Handler struct {
	uc ports.TokenUseCase
}

func New(uc ports.TokenUseCase) *Handler {
	return &Handler{uc: uc}
}

type tokenRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// TokenResponse follows the OAuth2 token response shape so clients can reuse
// standard tooling.
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	OrgID       string `json:"org_id"`
}

type errorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

func (h Handler) CreateToken(c echo.Context) error {
	var req tokenRequest
	if err := c.Bind(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "ERR0001", "invalid request body")
	}

	req.ClientID = strings.TrimSpace(req.ClientID)
	if req.ClientID == "" || req.ClientSecret == "" {
		return writeError(c, http.StatusBadRequest, "ERR0002", "client_id and client_secret are required")
	}

	result, err := h.uc.IssueToken(c.Request().Context(), req.ClientID, req.ClientSecret)
	if errors.Is(err, domain.TokenError) {
		return writeError(c, http.StatusUnauthorized, "ERR0003", "invalid credentials")
	}
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "ERR0004", "internal error")
	}

	return c.JSON(http.StatusOK, TokenResponse{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		ExpiresIn:   result.ExpiresIn,
		OrgID:       result.OrgID,
	})
}

func writeError(c echo.Context, status int, code, message string) error {
	return c.JSON(status, errorResponse{Code: code, Error: message})
}
