#!/bin/bash
set -e

# ==============================================================================
# Script de Release Atômico (1 Comando, 1 Commit, 1 Tag)
# ==============================================================================

BUMP_TYPE=""
EXPLICIT_VERSION=""
COMMIT_MSG=""

while [[ $# -gt 0 ]]; do
    case "$1" in
        --bump|-b)
            BUMP_TYPE="$2"
            shift 2
            ;;
        --version|-v)
            EXPLICIT_VERSION="$2"
            shift 2
            ;;
        --msg|-m)
            COMMIT_MSG="$2"
            shift 2
            ;;
        *)
            if [ -z "$COMMIT_MSG" ]; then
                COMMIT_MSG="$1"
            fi
            shift
            ;;
    esac
done

if ! command -v git-cliff >/dev/null 2>&1; then
    echo "❌ Erro: git-cliff não está instalado. Instale via: https://git-cliff.org/docs/installation"
    exit 1
fi

if [ -n "$BUMP_TYPE" ]; then
    ./scripts/bump.sh "$BUMP_TYPE"
    git add VERSION
elif [ -n "$EXPLICIT_VERSION" ]; then
    echo "$EXPLICIT_VERSION" > VERSION
    git add VERSION
    echo "Versão definida para $EXPLICIT_VERSION"
fi

TARGET_VER=$(cat VERSION | tr -d '[:space:]')
if [ -z "$TARGET_VER" ]; then
    echo "❌ Erro: Arquivo VERSION está vazio."
    exit 1
fi

if git rev-parse "$TARGET_VER" >/dev/null 2>&1; then
    echo "❌ Erro: A tag '$TARGET_VER' já existe no repositório."
    exit 1
fi

echo "🚀 Iniciando release $TARGET_VER (Commit -> Changelog -> Amend -> Tag)..."

# 1. Commit das mudanças
if [ -n "$COMMIT_MSG" ]; then
    echo "1️⃣  Criando commit com as mudanças..."
    git commit -m "$COMMIT_MSG"
else
    if [ -n "$(git status --porcelain)" ]; then
        echo "1️⃣  Criando commit com as mudanças pendentes..."
        git commit
    else
        echo "ℹ️  Nenhuma mudança pendente. Usando o último commit HEAD como base..."
    fi
fi

# 2. Gera CHANGELOG.md via git-cliff
echo "2️⃣  Gerando o CHANGELOG.md com git-cliff para a versão $TARGET_VER..."
git-cliff --tag "$TARGET_VER" -o CHANGELOG.md

# 3. Git amend do CHANGELOG.md
echo "3️⃣  Fazendo git amend do CHANGELOG.md no commit..."
git add CHANGELOG.md VERSION
git commit --amend --no-edit

# 4. Criação da Tag Git
echo "4️⃣  Criando a tag anotada $TARGET_VER no commit final..."
git tag -a "$TARGET_VER" -m "Release $TARGET_VER"

echo ""
echo "🎉 Release $TARGET_VER concluída com sucesso (1 Comando, 1 Commit)!"
echo "📌 Commit final: $(git rev-parse --short HEAD)"
echo "🏷️  Tag criada: $TARGET_VER"
echo "🚀 Para publicar execute:"
echo "   git push origin main --tags"
