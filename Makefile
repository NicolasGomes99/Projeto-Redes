# ==============================================================================
# Variáveis Globais Dinâmicas (Zero Hardcodes)
# ==============================================================================
NAME         ?= $(shell basename $(CURDIR))
VERSION      := $(shell cat VERSION 2>/dev/null || echo "0.1.0")
DOCKER_IMAGE ?= $(NAME)
DIST_DIR     := ./dist

.PHONY: all help init setup run test cover lint fmt build build-all \
        docker-build docker-up docker-down clean \
        bump patch minor major release changelog

# Comando padrão
all: help

## ℹ️ Ajuda
help:
	@echo "🛠️  Comandos disponíveis no Makefile ($(NAME) v$(VERSION)):"
	@echo ""
	@echo "  Inicialização e Ambiente:"
	@echo "    make init [module=...]  Inicializa o novo projeto e renomeia o módulo Go"
	@echo "    make setup              Instala Git hooks e baixa dependências"
	@echo ""
	@echo "  Desenvolvimento:"
	@echo "    make run                Executa o servidor localmente (cmd/main.go)"
	@echo "    make test               Executa os testes unitários"
	@echo "    make cover              Gera e abre o relatório de cobertura de testes"
	@echo "    make lint               Executa análise estática (vet e golangci-lint)"
	@echo "    make fmt                Formata o código-fonte Go"
	@echo ""
	@echo "  Compilação e Binários:"
	@echo "    make build              Compila o binário nativo para $(DIST_DIR)/$(NAME)"
	@echo "    make build-all          Compila binários para Linux, macOS e Windows"
	@echo "    make clean              Remove a pasta $(DIST_DIR) e arquivos temporários"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-build       Constrói a imagem Docker local ($(DOCKER_IMAGE):$(VERSION))"
	@echo "    make docker-up          Sobe a aplicação e PostgreSQL via docker-compose"
	@echo "    make docker-down        Para e remove os containers do docker-compose"
	@echo ""
	@echo "  Versionamento e Release:"
	@echo "    make patch              Incrementa versão de patch (ex: 0.1.0 -> 0.1.1)"
	@echo "    make minor              Incrementa versão minor (ex: 0.1.0 -> 0.2.0)"
	@echo "    make major              Incrementa versão major (ex: 0.1.0 -> 1.0.0)"
	@echo "    make changelog          Atualiza o CHANGELOG.md via git-cliff"
	@echo "    make release            Gera changelog, comita e cria tag Git"
	@echo ""

# ==============================================================================
# Inicialização e Setup
# ==============================================================================
init:
	@chmod +x scripts/init.sh
	@./scripts/init.sh "$(module)"

setup:
	@echo "Configurando o ambiente..."
	@go mod download 2>/dev/null || true
	@if [ -d ".git" ]; then \
		git config core.hooksPath .githooks && \
		chmod +x .githooks/* 2>/dev/null || true && \
		echo "✅ Git hooks instalados com sucesso (.githooks/)"; \
	fi

# ==============================================================================
# Desenvolvimento e Qualidade
# ==============================================================================
run:
	@go run cmd/main.go

test:
	@go test -v -race ./...

cover:
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out
	@echo "✅ Relatório de cobertura gerado: coverage.html"

lint:
	@echo "Executando go vet..."
	@go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "Executando golangci-lint..."; \
		golangci-lint run --timeout 5m; \
	else \
		echo "ℹ️  golangci-lint não encontrado. Instale para análises mais profundas: https://golangci-lint.run/"; \
	fi

fmt:
	@echo "Formatando arquivos Go..."
	@go fmt ./...
	@if command -v gofumpt >/dev/null 2>&1; then gofumpt -l -w .; fi
	@if command -v goimports >/dev/null 2>&1; then goimports -w .; fi

# ==============================================================================
# Compilação e Builds
# ==============================================================================
build:
	@mkdir -p $(DIST_DIR)
	@echo "📦 Compilando binário nativo para $(DIST_DIR)/$(NAME)..."
	@go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME) cmd/main.go
	@echo "✅ Sucesso! Executável: $(DIST_DIR)/$(NAME)"

build-all:
	@mkdir -p $(DIST_DIR)
	@echo "📦 Compilando para múltiplos sistemas operacionais (paralelo)..."
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME)-linux-amd64 cmd/main.go & \
	 CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME)-linux-arm64 cmd/main.go & \
	 CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME)-darwin-amd64 cmd/main.go & \
	 CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME)-darwin-arm64 cmd/main.go & \
	 CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -o $(DIST_DIR)/$(NAME)-windows-amd64.exe cmd/main.go & \
	 wait
	@echo "🔒 Gerando checksums SHA256..."
	@cd $(DIST_DIR) && sha256sum * > checksums.txt 2>/dev/null || shasum -a 256 * > checksums.txt
	@echo "✅ Binários e checksums.txt gerados com sucesso em $(DIST_DIR)/"

build-linux-static:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X 'main.Version=$(VERSION)'" -a -installsuffix cgo -o $(DIST_DIR)/$(NAME)-linux-amd64-static cmd/main.go

clean:
	@rm -rf $(DIST_DIR) coverage.out coverage.html
	@echo "🧹 Diretório $(DIST_DIR) limpo."

# ==============================================================================
# Docker
# ==============================================================================
docker-build:
	@echo "🐳 Construindo imagem Docker $(DOCKER_IMAGE):$(VERSION)..."
	@docker build --build-arg VERSION=$(VERSION) -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .

docker-up:
	@docker compose up -d --build

docker-down:
	@docker compose down

docker-secrets:
	@chmod +x scripts/set-docker-secrets.sh
	@./scripts/set-docker-secrets.sh $(user) $(token)

# ==============================================================================
# Versionamento SemVer e Release
# ==============================================================================
patch:
	@./scripts/bump.sh patch

minor:
	@./scripts/bump.sh minor

major:
	@./scripts/bump.sh major

changelog:
	@if command -v git-cliff >/dev/null 2>&1; then \
		TARGET_VER=$$(cat VERSION 2>/dev/null || echo "0.1.0"); \
		git-cliff --tag "$$TARGET_VER" -o CHANGELOG.md; \
		echo "✅ CHANGELOG.md atualizado para a versão $$TARGET_VER."; \
	else \
		echo "⚠️  git-cliff não está instalado. Instale via: https://git-cliff.org/docs/installation"; \
	fi

release:
	@chmod +x scripts/release.sh
	@./scripts/release.sh $(if $(bump),--bump $(bump)) $(if $(version),--version $(version)) $(if $(msg),--msg "$(msg)")

# ==============================================================================
# Dependências
# ==============================================================================
check-updates:
	@go list -u -m all

update-deps:
	@cd cmd && go get -u

cleanup-deps:
	@go mod tidy

update-go-version:
	@GO_VERSION=$$(go env GOVERSION | sed -E 's/[^0-9.]//g') && \
	echo "Atualizando para Go version $$GO_VERSION" && \
	go mod edit -go=$$GO_VERSION

cleanup-cache:
	@go clean -cache -modcache -i -r
