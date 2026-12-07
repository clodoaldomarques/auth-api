#!/usr/bin/env bash
# Hook ready.d do LocalStack: cria a tabela de tenants de forma idempotente.
set -euo pipefail

awslocal dynamodb create-table \
  --table-name AuthTenants \
  --attribute-definitions AttributeName=client_id,AttributeType=S \
  --key-schema AttributeName=client_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  >/dev/null 2>&1 || true

awslocal dynamodb describe-table --table-name AuthTenants >/dev/null
echo "AuthTenants pronta"
