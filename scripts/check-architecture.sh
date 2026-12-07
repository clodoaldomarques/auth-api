#!/usr/bin/env bash
# Guarda da regra de dependência: internal/core não pode conhecer adapters/infra.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

core="internal/core"

if [ ! -d "$core" ]; then
  echo "arch-check: $core ainda não existe; nada a verificar"
  exit 0
fi

forbidden=(
  'github.com/clodoaldomarques/auth-api/internal/adapters'
  'github.com/clodoaldomarques/auth-api/config'
  'github.com/aws/'
  'github.com/labstack/echo'
  'github.com/clodoaldomarques/core-sdk/pkg/aws'
)

failed=0
for pattern in "${forbidden[@]}"; do
  matches="$(grep -R -n -F --include='*.go' "$pattern" "$core" || true)"
  if [ -n "$matches" ]; then
    echo "arch-check: import proibido '$pattern' em:" >&2
    echo "$matches" >&2
    failed=1
  fi
done

if [ "$failed" -ne 0 ]; then
  exit 1
fi

echo "arch-check: core sem dependências de adapters/infra"
