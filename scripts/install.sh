#!/bin/bash
# DevFlow - Instalador interactivo
# ================================

set -e

# Colores
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}=======================================${NC}"
echo -e "${BLUE}   DevFlow - Instalador Interactivo   ${NC}"
echo -e "${BLUE}=======================================${NC}"
echo ""

# ── 1. Verificar dependencias ──────────────────────────────────────────────

check_go() {
    if ! command -v go &> /dev/null; then
        echo -e "${RED}Go no encontrado.${NC}"
        echo ""
        echo "Instala Go 1.22+ desde:"
        echo "  - macOS:   brew install go"
        echo "  - Linux:   https://go.dev/dl/"
        echo "  - Windows: winget install --id GoLang.Go"
        exit 1
    fi

    GO_VERSION=$(go version | grep -oE 'go[0-9]+\.[0-9]+' | head -1)
    echo -e "${GREEN}Go encontrado:${NC} $GO_VERSION"
}

check_git() {
    if ! command -v git &> /dev/null; then
        echo -e "${RED}Git no encontrado.${NC}"
        echo ""
        echo "Instala Git desde:"
        echo "  - macOS:   xcode-select --install"
        echo "  - Linux:   apt install git / dnf install git"
        echo "  - Windows: https://git-scm.com/download/win"
        exit 1
    fi

    GIT_VERSION=$(git --version | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
    echo -e "${GREEN}Git encontrado:${NC} $GIT_VERSION"
}

echo "Verificando dependencias..."
echo ""
check_go
check_git
echo ""

# ── 2. Compilar ────────────────────────────────────────────────────────────

echo "Compilando DevFlow..."
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_DIR"

if ! go build -o /tmp/devflow ./cmd/devflow; then
    echo -e "${RED}Error de compilacion.${NC}"
    exit 1
fi

echo -e "${GREEN}Compilacion exitosa.${NC}"
echo ""

# ── 3. Instalar binario ────────────────────────────────────────────────────

detect_install_path() {
    GOBIN=$(go env GOBIN)
    if [ -n "$GOBIN" ]; then
        echo "$GOBIN"
        return
    fi

    GOPATH=$(go env GOPATH)
    if [ -n "$GOPATH" ]; then
        echo "$GOPATH/bin"
        return
    fi

    echo "$HOME/go/bin"
}

INSTALL_PATH=$(detect_install_path)

echo "Instalando binario..."
echo -e "  Destino: ${BLUE}$INSTALL_PATH/devflow${NC}"

mkdir -p "$INSTALL_PATH"
mv /tmp/devflow "$INSTALL_PATH/devflow"
chmod +x "$INSTALL_PATH/devflow"

echo -e "${GREEN}Binario instalado.${NC}"
echo ""

# ── 4. Configurar PATH automáticamente ─────────────────────────────────────

if ! command -v devflow &> /dev/null; then
    SHELL_NAME=$(basename "$SHELL")
    case "$SHELL_NAME" in
        zsh)
            RC_FILE="$HOME/.zshrc"
            ;;
        bash)
            if [ -f "$HOME/.bash_profile" ]; then
                RC_FILE="$HOME/.bash_profile"
            else
                RC_FILE="$HOME/.bashrc"
            fi
            ;;
        *)
            RC_FILE=""
            ;;
    esac

    if [ -n "$RC_FILE" ]; then
        # Verificar si ya existe la línea
        if ! grep -q "$INSTALL_PATH" "$RC_FILE" 2>/dev/null; then
            echo "Configurando PATH en $RC_FILE..."
            echo "" >> "$RC_FILE"
            echo "# DevFlow" >> "$RC_FILE"
            echo "export PATH=\"$INSTALL_PATH:\$PATH\"" >> "$RC_FILE"
            echo -e "${GREEN}PATH configurado automaticamente.${NC}"

            # Exportar para la sesión actual
            export PATH="$INSTALL_PATH:$PATH"
        else
            echo "PATH ya configurado en $RC_FILE."
            export PATH="$INSTALL_PATH:$PATH"
        fi
    else
        echo -e "${YELLOW}Advertencia:${NC} Shell no reconocida ($SHELL_NAME)."
        echo "Anade manualmente a tu config:"
        echo -e "  ${BLUE}export PATH=\"$INSTALL_PATH:\$PATH\"${NC}"
    fi
    echo ""
else
    echo -e "${GREEN}devflow ya esta en el PATH.${NC}"
    echo ""
fi

# ── 5. Configuracion guiada (opcional) ─────────────────────────────────────

echo -e "${BLUE}=======================================${NC}"
echo -e "${BLUE}      Configuracion Interactiva       ${NC}"
echo -e "${BLUE}=======================================${NC}"
echo ""

read -p "Deseas configurar DevFlow ahora? (S/n): " CONFIGURE
CONFIGURE=${CONFIGURE:-S}

if [[ "$CONFIGURE" =~ ^[SsYy]$ ]]; then
    echo ""
    # Ejecutar devflow init
    if command -v devflow &> /dev/null; then
        devflow init
    else
        "$INSTALL_PATH/devflow" init
    fi
fi

# ── 6. Verificar instalacion ───────────────────────────────────────────────

echo ""
echo -e "${BLUE}=======================================${NC}"
echo -e "${BLUE}         Verificando instalacion      ${NC}"
echo -e "${BLUE}=======================================${NC}"
echo ""

if command -v devflow &> /dev/null; then
    devflow doctor
else
    "$INSTALL_PATH/devflow" doctor
fi

# ── 7. Resumen final ───────────────────────────────────────────────────────

echo ""
echo -e "${GREEN}=======================================${NC}"
echo -e "${GREEN}      Instalacion completada          ${NC}"
echo -e "${GREEN}=======================================${NC}"
echo ""
echo "Proximos pasos:"
echo ""
echo "  1. cd tu-repositorio"
echo "  2. devflow hooks install"
echo "  3. devflow push"
echo ""
echo "Para mas ayuda:"
echo "  devflow --help"
echo "  devflow <comando> --help"
echo ""
