api = auth-api
repository = clodoaldomarques

# Segredo HS256 compartilhado com os consumidores do Kong no lab.
JWT_SECRET ?= super-secret-demo
DEMO_SECRET ?= demo-secret

docker-up:
	@test -f .env || cp .env.example .env
	docker compose up -d --build

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f $(service)

up: docker-up

down: docker-down

run:
	export $$(cat .env | xargs) && go run cmd/main.go

build:
	docker build -t $(repository)/$(api):$(version) -f scripts/docker/api/Dockerfile .
	docker tag $(repository)/$(api):$(version) $(repository)/$(api):latest

push:
	docker push $(repository)/$(api):$(version)
	docker push $(repository)/$(api):latest

publish: build push

version:
	docker images | grep $(api)

restart: down up

logs:
	docker compose logs

terraform:
	bash scripts/terraform/apply.sh

# Cria/atualiza o Secret com o segredo HS256. Não versionado.
secret:
	kubectl create secret generic auth-api-secrets \
		--from-literal=JWT_SECRET=$(JWT_SECRET) \
		--dry-run=client -o yaml | kubectl apply -f -

# Aplica somente os manifests. Os recursos AWS do lab são provisionados pelo
# infra-local (`make provision`); o Terraform abaixo é referência para AWS real.
apply: secret
	kubectl apply -f scripts/k8s/

# Reprovisiona os dois tenants de demonstração no DynamoDB.
seed:
	kubectl delete job auth-api-seed --ignore-not-found
	kubectl apply -f scripts/k8s/jobs/seed-job.yaml
	kubectl wait --for=condition=complete job/auth-api-seed --timeout=180s

destroy:
	kubectl delete -f scripts/k8s/ --ignore-not-found
	kubectl delete job auth-api-seed --ignore-not-found

reload: destroy apply

# Pede um token ao auth-api através do Kong (NodePort 30080).
token:
	curl -s -X POST "http://$$(minikube ip):30080/auth-api/v1/auth/token" \
		-H 'Content-Type: application/json' \
		-d '{"client_id":"demo-client","client_secret":"$(DEMO_SECRET)"}'

# =============================================================================
# Arquitetura e testes
# =============================================================================

.PHONY: arch-check
arch-check:
	bash scripts/check-architecture.sh

test:
	go test ./... -count=1

cover:
	go test ./... -coverprofile cover.out
	go tool cover -func cover.out
