package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"

	caws "github.com/clodoaldomarques/core-sdk/pkg/aws"
	"github.com/clodoaldomarques/core-sdk/pkg/otel"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"

	"github.com/clodoaldomarques/auth-api/config"
	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/auth"
	"github.com/clodoaldomarques/auth-api/internal/adapters/inbound/http/server"
	"github.com/clodoaldomarques/auth-api/internal/adapters/outbound/dynamodb"
	"github.com/clodoaldomarques/auth-api/internal/adapters/outbound/token"
	application "github.com/clodoaldomarques/auth-api/internal/core/auth/application"
)

func main() {
	ctx := context.Background()
	otel.Start(ctx)

	// Composition root: único lugar que conhece adapters concretos e ambiente.
	cfg := config.New()
	if cfg.JWTSecret == "" {
		logger.Fatal(ctx, "JWT_SECRET é obrigatório", logger.Fields{})
	}

	awsCfg, err := caws.NewCustomConfig(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, fmt.Sprintf("erro ao carregar configuração AWS: %v", err), logger.Fields{})
	}

	repository := dynamodb.New(awsdynamodb.NewFromConfig(awsCfg), cfg.TenantsTable)
	issuer := token.New(cfg.JWTSecret)
	service := application.New(repository, issuer, cfg.TokenTTL)
	handler := auth.New(service)
	s := server.New(handler, repository)

	go func() {
		if err := s.Start(cfg.AppPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, err.Error(), logger.Fields{})
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := s.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("Erro no shutdown do servidor HTTP: %v\n", err)
	}
}
