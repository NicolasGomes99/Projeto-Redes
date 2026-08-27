#!/bin/bash
set -e

# ==============================================================================
# Script de Inicialização de Novos Projetos a partir do Template Golang
# Uso:
#   ./scripts/init.sh [nome-do-modulo]
#   make init module=github.com/usuario/meu-projeto
# ==============================================================================

NEW_MODULE="$1"
CURRENT_DIR_NAME=$(basename "$PWD")

echo "🚀 Inicializando novo projeto Golang..."

# Se não foi fornecido argumento, pergunta interativamente ou usa o nome do diretório
if [ -z "$NEW_MODULE" ]; then
    if [ -t 0 ]; then
        read -p "👉 Informe o nome do módulo Go (ex: github.com/user/app ou $CURRENT_DIR_NAME): " NEW_MODULE
    fi
fi

if [ -z "$NEW_MODULE" ]; then
    NEW_MODULE="$CURRENT_DIR_NAME"
fi

echo "📦 Configurando módulo como: $NEW_MODULE"

# Identifica o módulo atual no go.mod se existir
OLD_MODULE=""
if [ -f "go.mod" ]; then
    OLD_MODULE=$(head -n 1 go.mod | awk '{print $2}')
fi

if [ -z "$OLD_MODULE" ]; then
    OLD_MODULE="github.com/nettojulio/golang-template"
    echo "module $NEW_MODULE" > go.mod
    echo "go 1.26" >> go.mod
else
    go mod edit -module "$NEW_MODULE"
fi

# Substitui o caminho do módulo antigo nos arquivos .go se for diferente
if [ -n "$OLD_MODULE" ] && [ "$OLD_MODULE" != "$NEW_MODULE" ]; then
    echo "🔄 Atualizando referências de import nos arquivos .go..."
    # Compatível com Linux e macOS (BSD sed)
    find . -name "*.go" -type f -exec sed -i "s|$OLD_MODULE|$NEW_MODULE|g" {} +
fi

# Baixa e organiza dependências
echo "📥 Executando go mod tidy..."
go mod tidy

# Configura hooks do Git se estiver em um repositório git
COMMIT_AMENDED=false
if [ -d ".git" ]; then
    echo "⚓ Configurando Git hooks locais..."
    git config core.hooksPath .githooks
    chmod +x .githooks/* 2>/dev/null || true

    # Verifica se existe histórico Git e se o último commit é "Initial commit"
    if git rev-parse --verify HEAD >/dev/null 2>&1; then
        LAST_COMMIT_MSG=$(git log -1 --pretty=%B | tr -d '\r\n')
        TOTAL_COMMITS=$(git rev-list --count HEAD 2>/dev/null || echo "0")

        if [ "$TOTAL_COMMITS" -eq 1 ] || [[ "$LAST_COMMIT_MSG" == *"Initial commit"* ]]; then
            RENAME_COMMIT="s"
            if [ -t 0 ]; then
                echo ""
                read -p "🔄 Deseja renomear o primeiro commit para 'chore: initial commit project' (Conventional Commits)? (S/n): " USER_INPUT
                if [ -n "$USER_INPUT" ]; then
                    RENAME_COMMIT="$USER_INPUT"
                fi
            fi

            if [[ "$RENAME_COMMIT" =~ ^[Ss]$ ]]; then
                echo "📝 Atualizando commit inicial para 'chore: initial commit project'..."
                git add .
                git commit --amend -m "chore: initial commit project" --no-verify >/dev/null 2>&1 || true
                COMMIT_AMENDED=true
                echo "✅ Commit inicial padronizado com sucesso!"
            fi
        fi
    fi
fi

# Garante permissões de execução nos scripts
chmod +x scripts/*.sh 2>/dev/null || true

echo ""
echo "✅ Projeto inicializado com sucesso!"
echo "--------------------------------------------------------"
echo "  • Módulo:    $NEW_MODULE"
echo "  • Versão:    $(cat VERSION 2>/dev/null || echo '0.1.0')"
echo "--------------------------------------------------------"
echo "👉 Próximos passos:"
if [ "$COMMIT_AMENDED" = true ]; then
    echo "   1. Sincronize o Git:     git push origin main --force-with-lease"
    echo "   2. Execute a aplicação:  make run"
    echo "   3. Rode os testes:       make test"
    echo "   4. Suba com Docker:      make docker-up"
else
    echo "   1. Execute a aplicação:  make run"
    echo "   2. Rode os testes:       make test"
    echo "   3. Suba com Docker:      make docker-up"
fi
echo ""
