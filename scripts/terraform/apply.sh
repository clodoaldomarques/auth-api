#!/usr/bin/env bash
# Apply com espera pelo LocalStack, no mesmo formato dos outros repos do lab.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

if [ ! -d "scripts/terraform/.terraform" ]; then
  terraform -chdir=scripts/terraform init
fi

until nc -z 192.168.67.2 30002; do
  echo "waiting for localstack"
  sleep 2
done

terraform -chdir=scripts/terraform plan
terraform -chdir=scripts/terraform apply -auto-approve
