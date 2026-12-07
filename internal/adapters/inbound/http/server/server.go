package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	otelecho "github.com/clodoaldomarques/core-sdk/pkg/otel/echo"
	"github.com/clodoaldomarques/core-sdk/pkg/otel/tracer"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"

	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/auth"
	"github.com/clodoaldomarques/auth-api/internal/core/auth/ports"
)

type Server struct {
	http   *echo.Echo
	health ports.HealthChecker
}

func New(handler *auth.Handler, health ports.HealthChecker) *Server {
	s := &Server{
		http:   echo.New(),
		health: health,
	}
	s.routes(handler)
	return s
}

func (s *Server) routes(handler *auth.Handler) {
	s.http.Use(tracer.Interceptor())
	// O corpo do POST /v1/auth/token contém client_secret: nunca logue request
	// bodies neste serviço. A redação do core-sdk ainda é um stub.
	s.http.Use(logger.InterceptorWithConfig(logger.InterceptorConfig{
		LogRequestBody: false,
		SkipPaths:      []string{"/health/live", "/health/ready"},
	}))
	s.http.Use(otelecho.Interceptor())

	s.http.GET("/health/live", s.Liveness)
	s.http.GET("/health/ready", s.Readiness)
	s.http.POST("/v1/auth/token", handler.CreateToken)
}

func (s *Server) Start(port int) error {
	return s.http.Start(fmt.Sprintf(":%d", port))
}

// ServeHTTP exposes the underlying Echo router so tests and embedders can mount
// the server without starting a listener.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.http.ServeHTTP(w, r)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s *Server) Liveness(c echo.Context) error {
	return c.NoContent(http.StatusOK)
}

func (s *Server) Readiness(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 500*time.Millisecond)
	defer cancel()

	if err := s.health.Health(ctx); err != nil {
		return c.NoContent(http.StatusServiceUnavailable)
	}

	return c.NoContent(http.StatusOK)
}
