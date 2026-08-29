# Stage 1: Build da aplicação (Debian-based)
FROM golang:1.25 AS builder

WORKDIR /app

# Cache inteligente de dependências Go
COPY go.mod go.sum* ./
RUN if [ -f go.mod ]; then go mod download; fi

# Copia o código-fonte
COPY . ./

# Dependências CGO (SQLite3 e Libpcap) no Debian
RUN apt-get update && apt-get install -y gcc libpcap-dev

# Parâmetros automáticos do Docker Buildx para cross-compilation nativo
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

# Compilação com CGO_ENABLED=1. 
# Usamos dynamic linking com Debian pois a imagem base final também é Debian
RUN CGO_ENABLED=1 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
    -ldflags="-s -w -X 'main.Version=${VERSION}'" \
    -o /app/server cmd/main.go

# Stage 2: Imagem final (Debian Slim para suporte a CGO/glibc e libpcap)
FROM debian:bookworm-slim

WORKDIR /app

# Instala o libpcap em runtime (necessário para dynamic linking)
RUN apt-get update && apt-get install -y libpcap0.8 && rm -rf /var/lib/apt/lists/*

# Copia o binário compilado
COPY --from=builder /app/server /app/server

# Porta padrão de execução
EXPOSE 8080

# Executa com usuário não-root por segurança (criando o user)
RUN useradd -m -s /bin/sh nonroot
USER nonroot

ENTRYPOINT ["/app/server"]
