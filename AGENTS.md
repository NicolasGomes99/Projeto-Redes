# 🤖 AGENTS.md — Guia Universal para Agentes de IA

Bem-vindo, Agente de IA! Este documento é a sua fonte primária de contexto, regras e instruções ao operar neste repositório. Ele é **100% agnóstico a ferramentas e modelos** (compatível com Claude, ChatGPT, Gemini, Antigravity, Cursor, Windsurf, Copilot, etc.).

---

## 🎯 1. Identidade e Propósito do Repositório

Este repositório é um **template base de nível de produção para novos projetos em Golang**. Ele fornece:
* Servidor HTTP com biblioteca padrão (`net/http`) e roteamento idiomático (Go 1.22+).
* Leitura estruturada de configurações via variáveis de ambiente com defaults seguros ([internal/config/](internal/config/)).
* Encerramento gracioso (*Graceful Shutdown*) com captura de sinais do SO (`SIGINT`, `SIGTERM`).
* Logs estruturados com `log/slog` da biblioteca padrão.
* Automação de ciclo de vida com `Makefile` dinâmico (sem valores hardcoded).
* Validação de Conventional Commits nativa via Git Hooks ([.githooks/commit-msg](.githooks/commit-msg)).
* Versionamento SemVer com [scripts/bump.sh](scripts/bump.sh) e Changelogs via [git-cliff](cliff.toml).
* Containerização segura em multi-stage com **Google Distroless** ([Dockerfile](Dockerfile)) e orquestração local ([docker-compose.yaml](docker-compose.yaml)).

---

## 🚀 2. Inicialização de um Novo Projeto (Bootstrap)

Quando você for solicitado a inicializar um **novo projeto** a partir deste template:
1. Execute o comando de inicialização informando o módulo desejado:
   ```bash
   make init module=github.com/usuario/meu-novo-projeto
   ```
2. O script [scripts/init.sh](scripts/init.sh) irá automaticamente:
   * Configurar o [go.mod](go.mod) com o novo módulo.
   * Atualizar todos os imports nos arquivos `.go`.
   * Executar `go mod tidy`.
   * Configurar os Git hooks locais (`.githooks/`).
   * Oferecer a padronização do primeiro commit para `chore: initial commit project`.

---

## ⚡ 3. Tabela de Comandos (`Makefile`)

| Comando | Descrição |
|---|---|
| `make init [module=...]` | Inicializa o novo projeto e renomeia o módulo Go |
| `make setup` | Instala Git hooks e sincroniza dependências |
| `make run` | Executa o servidor HTTP via [cmd/main.go](cmd/main.go) |
| `make test` | Executa todos os testes unitários (`go test -v ./...`) |
| `make cover` | Gera e abre relatório visual de cobertura (`coverage.html`) |
| `make lint` | Executa análise estática (`go vet` e `golangci-lint`) |
| `make fmt` | Formata o código com `go fmt`, `gofumpt` e `goimports` |
| `make build` | Compila o binário nativo da aplicação em `./dist/` |
| `make build-all` | Compila binários multiplataforma (Linux, macOS, Windows) e gera `checksums.txt` |
| `make docker-up` | Sobe a aplicação e PostgreSQL via `docker compose` |
| `make docker-down` | Para e remove containers locais |
| `make docker-secrets` | Configura credenciais do Docker Hub no repositório atual via `gh` |
| `make patch` \| `minor` \| `major` | Incrementa a versão semântica ([VERSION](VERSION)) |
| `make release` | Gera changelog com `git-cliff`, comita e cria tag Git |
| `make release [msg=...]` | Gera changelog com `git-cliff`, comita e cria tag Git em 1 único commit |

---

## 🏗️ 4. Arquitetura e Layout de Pacotes

A aplicação segue a convenção canônica do ecossistema Go:

```
├── cmd/
│   └── main.go                 # Ponto de entrada: bootstrap, config, router e graceful shutdown
├── internal/                   # Código privado da aplicação (não importável externamente)
│   ├── config/                 # Carregamento e validação de configurações e env vars
│   ├── handler/                # Handlers HTTP REST, middlewares e roteamento
│   ├── service/                # Regras de negócio e casos de uso (opcional/sob demanda)
│   ├── repository/             # Acesso a banco de dados e persistência (opcional/sob demanda)
│   └── model/                  # Entidades e estruturas de domínio (opcional/sob demanda)
├── migration/                  # Scripts SQL de migração e inicialização do banco
├── scripts/                    # Scripts utilitários (init.sh, build.sh, bump.sh, release.sh, set-docker-secrets.sh)
├── .github/workflows/          # Pipelines CI/CD (ci.yml, release.yml com Docker Publish)
├── .githooks/                  # Hooks nativos de commit (Conventional Commits)
├── AGENTS.md                   # Guia de governança para Agentes de IA
├── Dockerfile                  # Multi-stage build com Distroless
├── docker-compose.yaml         # Ambiente local com App + PostgreSQL
└── Makefile                    # Automação de tarefas
```

---

## 📐 5. Padrões de Código e Diretrizes Go

Ao escrever ou modificar código Go:
1. **Tratamento Explícito de Erros**: Sempre retorne e encadeie erros com `fmt.Errorf("contexto da operação: %w", err)`. Nunca descarte erros com `_`.
2. **Sem Panics**: Nunca use `panic()` em código de produção; trate as falhas e retorne erros graciosamente.
3. **Context Awareness**: Propague `context.Context` em operações de I/O, banco de dados, rede e chamadas assíncronas.
4. **Logs Estruturados**: Use exclusivamente `log/slog` com chaves e valores contextuais (ex: `slog.Info("msg", "key", val)`).
5. **Roteamento Moderno**: Utilize os recursos nativos do `net/http.ServeMux` (Go 1.22+) com métodos embutidos (ex: `"GET /items"`, `"POST /items/{id}"`).
6. **Testes Automatizados**: Escreva testes unitários (`*_test.go`) usando a biblioteca padrão `testing` e `net/http/httptest`.
7. **Verificação Pré-Conclusão**: Antes de finalizar qualquer alteração, SEMPRE execute:
   ```bash
   make test && make lint
   ```

---

## 🏷️ 6. Padrão de Commits (Conventional Commits)

O hook em [.githooks/commit-msg](.githooks/commit-msg) rejeitará commits fora do padrão:
```
tipo(escopo-opcional): descrição curta no imperativo
```
* Exemplos:
  - `feat(user): add endpoint to find user by id`
  - `fix(config): handle missing database password gracefully`
  - `test(handler): add unit tests for health endpoint`
  - `chore(deps): update module dependencies`
