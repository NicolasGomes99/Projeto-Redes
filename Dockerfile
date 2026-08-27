# Stage 1: Build da aplicação (executado na plataforma nativa do host para máxima velocidade)
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder

WORKDIR /app

# Cache inteligente de dependências Go
COPY go.mod go.sum* ./
RUN if [ -f go.mod ]; then go mod download; fi

# Copia o código-fonte
COPY . ./

# Parâmetros automáticos do Docker Buildx para cross-compilation nativo
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

# Compilação estática ultrarrápida com cross-compilation nativo do Go (sem overhead de emulação QEMU)
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
    -ldflags="-s -w -X 'main.Version=${VERSION}'" \
    -o /app/server cmd/main.go

# Stage 2: Imagem final mínima e segura (Google Distroless na arquitetura de destino)
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Copia o binário compilado
COPY --from=builder /app/server /app/server

# Porta padrão de execução
EXPOSE 8080

# Executa com usuário não-root por segurança
USER nonroot:nonroot

ENTRYPOINT ["/app/server"]
