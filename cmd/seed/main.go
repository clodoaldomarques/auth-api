// Command seed inserts the demo tenants into DynamoDB. It is intended for the
// local lab (LocalStack); running it against a real table is idempotent because
// it overwrites the same two items.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"golang.org/x/crypto/bcrypt"

	caws "github.com/clodoaldomarques/core-sdk/pkg/aws"

	"github.com/clodoaldomarques/auth-api/config"
)

type demo struct {
	clientID string
	orgID    string
	secret   string
}

func main() {
	ctx := context.Background()
	cfg := config.New()

	awsCfg, err := caws.NewCustomConfig(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao carregar configuração AWS: %v\n", err)
		os.Exit(1)
	}

	client := awsdynamodb.NewFromConfig(awsCfg)

	demos := []demo{
		{clientID: "demo-client", orgID: "TN-12345678", secret: env("AUTH_DEMO_SECRET", "demo-secret")},
		{clientID: "demo-client-2", orgID: "TN-87654321", secret: env("AUTH_DEMO_SECRET_2", "demo-secret-2")},
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, d := range demos {
		hash, err := bcrypt.GenerateFromPassword([]byte(d.secret), bcrypt.DefaultCost)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro ao gerar hash de %s: %v\n", d.clientID, err)
			os.Exit(1)
		}

		_, err = client.PutItem(ctx, &awsdynamodb.PutItemInput{
			TableName: aws.String(cfg.TenantsTable),
			Item: map[string]types.AttributeValue{
				"client_id":          &types.AttributeValueMemberS{Value: d.clientID},
				"org_id":             &types.AttributeValueMemberS{Value: d.orgID},
				"client_secret_hash": &types.AttributeValueMemberS{Value: string(hash)},
				"active":             &types.AttributeValueMemberBOOL{Value: true},
				"created_at":         &types.AttributeValueMemberS{Value: now},
				"updated_at":         &types.AttributeValueMemberS{Value: now},
			},
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro ao gravar %s: %v\n", d.clientID, err)
			os.Exit(1)
		}

		fmt.Printf("tenant %s (%s) gravado em %s\n", d.clientID, d.orgID, cfg.TenantsTable)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
