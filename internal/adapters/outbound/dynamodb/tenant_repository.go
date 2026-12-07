package dynamodb

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/clodoaldomarques/auth-api/internal/core/auth/domain"
)

// Repository stores tenants in DynamoDB. The partition key is client_id; there
// is no sort key.
type Repository struct {
	client *dynamodb.Client
	table  string
}

func New(client *dynamodb.Client, table string) *Repository {
	return &Repository{client: client, table: table}
}

func (r *Repository) FindByClientID(ctx context.Context, clientID string) (domain.Tenant, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: map[string]types.AttributeValue{
			"client_id": &types.AttributeValueMemberS{Value: clientID},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return domain.Tenant{}, err
	}
	if len(out.Item) == 0 {
		return domain.Tenant{}, domain.ErrTenantNotFound
	}

	var item tenantItem
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return domain.Tenant{}, err
	}

	return item.toDomain(), nil
}

func (r *Repository) Health(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.table),
	})
	return err
}

type tenantItem struct {
	ClientID   string `dynamodbav:"client_id"`
	OrgID      string `dynamodbav:"org_id"`
	SecretHash string `dynamodbav:"client_secret_hash"`
	Active     bool   `dynamodbav:"active"`
	CreatedAt  string `dynamodbav:"created_at"`
	UpdatedAt  string `dynamodbav:"updated_at"`
}

func (i tenantItem) toDomain() domain.Tenant {
	created, _ := time.Parse(time.RFC3339, i.CreatedAt)
	updated, _ := time.Parse(time.RFC3339, i.UpdatedAt)

	return domain.Tenant{
		ClientID:   i.ClientID,
		OrgID:      i.OrgID,
		SecretHash: i.SecretHash,
		Active:     i.Active,
		CreatedAt:  created,
		UpdatedAt:  updated,
	}
}
