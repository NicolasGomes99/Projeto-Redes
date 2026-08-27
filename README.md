# 🚀 Golang Starter Template

![Banner do Projeto](https://cdn.dribbble.com/userupload/42462891/file/original-2f612076f7073b798d9b17f647e8d0f2.gif)

Template base de nível de produção para novos microsserviços, APIs REST e ferramentas em **Golang**. Desenvolvido com foco em alta performance, código idiomático sem dependências externas desnecessárias, segurança (**Google Distroless**), automação nativa (**Makefile**, Git Hooks, git-cliff) e suporte nativo para **Agentes de IA** (Claude, ChatGPT, Gemini, Cursor, Copilot).

---

## ✨ Principais Recursos

* ⚡ **Servidor HTTP Idiomático**: Roteamento nativo moderno (`net/http.ServeMux` do Go 1.22+) com métodos REST embutidos.
* 🛡️ **Graceful Shutdown**: Encerramento gracioso com captura de sinais `SIGINT`/`SIGTERM` e timeout configurável.
* ⚙️ **Configuração Estruturada**: Leitura tipada de variáveis de ambiente com defaults seguros ([internal/config/](internal/config/)).
* 🪵 **Logs Estruturados Nativos**: Logging de alta performance via `log/slog` da biblioteca padrão.
* 🧪 **Testes Automatizados Prontos**: Suíte de testes unitários funcional out-of-the-box para handlers e configurações.
* 🔒 **Conventional Commits Nativo**: Validação via Git Hooks ([.githooks/commit-msg](.githooks/commit-msg)) sem necessidade de Node.js/npm.
* 🏷️ **Versionamento SemVer Automatizado**: Gerenciado via arquivo [VERSION](VERSION) e [scripts/bump.sh](scripts/bump.sh).
* 📝 **Changelogs Automáticos**: Geração profissional de notas de release com `git-cliff` ([cliff.toml](cliff.toml)).
* 🐳 **Containerização Otimizada**: Multi-stage build com imagem final mínima e segura **Google Distroless**.
* 🗄️ **Banco Relacional Pronto**: PostgreSQL 17 configurado no [docker-compose.yaml](docker-compose.yaml) com healthcheck e scripts em [migration/](migration/).
* 🤖 **AI-Ready**: Guia consolidado de governança e arquitetura em [AGENTS.md](AGENTS.md).

---

## 🚀 Como Começar em 10 Segundos

### 1. Clonar ou Usar como Template
```bash
git clone https://github.com/seu-usuario/meu-novo-projeto.git
cd meu-novo-projeto
```

### 2. Inicializar o Projeto (1 Comando)
Execute o comando `make init` passando o nome do seu módulo Go:
```bash
make init module=github.com/seu-usuario/meu-novo-projeto
```
> *Este comando renomeia o `go.mod`, ajusta os imports nos arquivos Go, sincroniza dependências, ativa os Git Hooks locais e oferece a padronização do commit inicial para Conventional Commits (`chore: initial commit project`).*

### 3. Executar a Aplicação
```bash
make run
```
Acesse `http://localhost:8080` ou teste o healthcheck:
```bash
curl http://localhost:8080/health
```

---

## 🐳 Executar com Docker Compose (App + PostgreSQL)

```bash
make docker-up
```
Para parar os containers:
```bash
make docker-down
```

---

## 📋 Tabela de Comandos (`Makefile`)

| Comando | Descrição |
|---|---|
| `make init [module=...]` | Inicializa o novo projeto e renomeia o módulo Go |
| `make setup` | Instala Git hooks e sincroniza dependências |
| `make run` | Executa a aplicação localmente (`cmd/main.go`) |
| `make test` | Executa a suíte de testes unitários |
| `make cover` | Gera e abre relatório visual de cobertura (`coverage.html`) |
| `make lint` | Executa análise estática com `go vet` e `golangci-lint` |
| `make fmt` | Formata todo o código-fonte Go |
| `make build` | Compila o binário nativo em `./dist/` |
| `make build-all` | Compila binários multiplataforma (Linux, macOS, Windows) e gera `checksums.txt` |
| `make docker-build` | Constrói a imagem Docker local da aplicação |
| `make docker-up` | Sobe o ambiente completo (App + PostgreSQL) via Docker |
| `make docker-down` | Para e remove os containers Docker |
| `make docker-secrets` | Configura credenciais do Docker Hub no repositório atual via `gh` |
| `make patch` \| `minor` \| `major` | Incrementa versão SemVer (`0.1.0` -> `0.1.1`, etc.) |
| `make release` | Gera changelog com `git-cliff`, comita e cria tag Git |
| `make release [msg=...]` | Gera changelog com `git-cliff`, comita e cria tag Git em 1 único commit |

---

## 🏗️ Estrutura do Projeto

```
.
├── cmd/
│   └── main.go                 # Ponto de entrada: bootstrap, config, router e graceful shutdown
├── internal/                   # Código interno da aplicação
│   ├── config/                 # Leitura e validação de configurações / env vars
│   │   ├── config.go
│   │   └── config_test.go
│   └── handler/                # Handlers HTTP REST e rotas
│       ├── handler.go
│       └── handler_test.go
├── migration/                  # Scripts SQL de inicialização do PostgreSQL
│   └── docker-database-initial.sql
├── scripts/                    # Automações de inicialização, build e versionamento
│   ├── init.sh
│   ├── build.sh
│   ├── bump.sh
│   ├── release.sh
│   └── set-docker-secrets.sh
├── .github/workflows/          # Pipelines CI/CD (ci.yml, release.yml com Docker Publish)
├── .githooks/                  # Hooks nativos de commit (Conventional Commits)
├── AGENTS.md                   # Guia de governança para Agentes de IA
├── Dockerfile                  # Multi-stage build com Distroless
├── docker-compose.yaml         # Orquestração local (App + PostgreSQL)
└── Makefile                    # Comandos de automação do ciclo de vida
```

---

## 🏷️ Padrão de Commits

O repositório possui validação nativa de **Conventional Commits**:
```
tipo(escopo-opcional): descrição curta no imperativo
```
* Exemplos:
  - `feat(user): add endpoint to find user by id`
  - `fix(config): handle missing database port gracefully`
  - `test(handler): add tests for new routes`
  - `chore(deps): update dependencies`
