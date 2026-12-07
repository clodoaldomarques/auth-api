package config

import (
	"sync"
	"time"

	"github.com/clodoaldomarques/core-sdk/pkg/env"
)

// Config agrupa o ambiente do auth-api. Valores são lidos uma vez no primeiro
// New(); opções permitem sobrescrever em testes.
type Config struct {
	AppPort            int
	AwsAddress         string
	AwsRegion          string
	AwsAccessKeyID     string
	AwsSecretAccessKey string
	TenantsTable       string
	JWTSecret          string
	TokenTTL           time.Duration
}

type Option func(*Config)

var (
	singleton sync.Once
	instance  *Config
)

func New(options ...Option) *Config {
	singleton.Do(func() {
		instance = &Config{
			AppPort:            env.GetInt("APP_PORT", 5003),
			AwsAddress:         env.GetString("AWS_ADDRESS", ""),
			AwsRegion:          env.GetString("AWS_REGION", ""),
			AwsAccessKeyID:     env.GetString("AWS_ACCESS_KEY_ID", ""),
			AwsSecretAccessKey: env.GetString("AWS_SECRET_ACCESS_KEY", ""),
			TenantsTable:       env.GetString("AUTH_TENANTS_TABLE", "AuthTenants"),
			JWTSecret:          env.GetString("JWT_SECRET", ""),
			TokenTTL:           time.Duration(env.GetInt("TOKEN_TTL_SECONDS", 3600)) * time.Second,
		}
	})

	for _, opt := range options {
		opt(instance)
	}

	return instance
}

func (c Config) Region() string          { return c.AwsRegion }
func (c Config) Address() string         { return c.AwsAddress }
func (c Config) AccessKeyID() string     { return c.AwsAccessKeyID }
func (c Config) SecretAccessKey() string { return c.AwsSecretAccessKey }

func WithAppPort(port int) Option {
	return func(c *Config) { c.AppPort = port }
}

func WithJWTSecret(secret string) Option {
	return func(c *Config) { c.JWTSecret = secret }
}

func WithTokenTTL(ttl time.Duration) Option {
	return func(c *Config) { c.TokenTTL = ttl }
}
