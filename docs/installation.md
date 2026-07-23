# Instalación

## Requisitos

- **Go 1.26** o superior.
- **git** instalado y accesible en el `PATH`.
- Acceso a una instancia de **GitLab** (on-prem o gitlab.com) con un _Personal Access Token_ con scope `api`.
- Acceso a **Jira** (Cloud o Server) para el tracking y las transiciones automáticas.

Verifica las versiones:

```bash
go version
git --version
```

---

## macOS

### 1. Instalar Go

Con Homebrew:

```bash
brew install go
```

Comprueba que tienes al menos Go 1.26:

```bash
go version
```

### 2. Clonar y compilar

```bash
git clone <url-del-repo-devflow> ~/dev/devflow
cd ~/dev/devflow
make install
```

`make install` ejecuta `go install ./cmd/devflow`, que deja el binario en `$(go env GOPATH)/bin/devflow` (por defecto `~/go/bin/devflow`).

### 3. Añadir `GOPATH/bin` al `PATH`

Si no lo tienes, añade a `~/.zshrc` (o `~/.bash_profile`):

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

Recarga la shell:

```bash
source ~/.zshrc
```

Comprueba que funciona:

```bash
devflow --version
```

### 4. Crear la configuración

```bash
mkdir -p "$HOME/Library/Application Support/devflow"
$EDITOR "$HOME/Library/Application Support/devflow/config.yaml"
```

Contenido mínimo:

```yaml
gitlab:
  host: https://gitlab.example.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx

defaults:
  remote: origin
  target_branch: develop
```

Más opciones en [configuration.md](./configuration.md).

### 5. (Opcional) Instalar los hooks en tus repos

Dentro de cada repo:

```bash
cd /ruta/al/repo
devflow hooks install
```

### 6. Verificar

```bash
devflow doctor
```

---

## Windows

Recomendado: **PowerShell** (5.1 o PowerShell 7+). También funciona con Git Bash / WSL siguiendo las instrucciones de macOS/Linux.

### 1. Instalar Go y Git

- Descarga Go desde <https://go.dev/dl/> (o `winget install --id GoLang.Go`).
- Descarga Git desde <https://git-scm.com/download/win> (o `winget install --id Git.Git`).

Reinicia PowerShell y verifica:

```powershell
go version
git --version
```

### 2. Clonar y compilar

```powershell
git clone <url-del-repo-devflow> $HOME\dev\devflow
cd $HOME\dev\devflow
go install .\cmd\devflow
```

Esto instala `devflow.exe` en `$(go env GOPATH)\bin`, normalmente `C:\Users\<tu-usuario>\go\bin`.

### 3. Añadir `GOPATH\bin` al `PATH`

Sólo la primera vez, en PowerShell:

```powershell
$goBin = (go env GOPATH) + "\bin"
[Environment]::SetEnvironmentVariable(
  "Path",
  [Environment]::GetEnvironmentVariable("Path", "User") + ";" + $goBin,
  "User"
)
```

Cierra y vuelve a abrir PowerShell. Verifica:

```powershell
devflow --version
```

### 4. Crear la configuración

En Windows la configuración vive en:

```
%APPDATA%\devflow\config.yaml
```

Es decir, algo como `C:\Users\<tu-usuario>\AppData\Roaming\devflow\config.yaml`.

Crear el archivo:

```powershell
$cfgDir = "$env:APPDATA\devflow"
New-Item -ItemType Directory -Force -Path $cfgDir | Out-Null
notepad "$cfgDir\config.yaml"
```

Contenido mínimo:

```yaml
gitlab:
  host: https://gitlab.example.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx

defaults:
  remote: origin
  target_branch: develop
```

### 5. (Opcional) Instalar los hooks en tus repos

Los hooks son scripts `sh`; en Windows necesitas **Git Bash** o **WSL** (Git para Windows los ejecuta automáticamente porque incluye `sh.exe`):

```powershell
cd C:\ruta\al\repo
devflow hooks install
```

> Si abres el repo desde una shell sin `sh` disponible, los hooks no se ejecutarán, pero los comandos `devflow push`, `devflow status`, etc. siguen funcionando.

### 6. Verificar

```powershell
devflow doctor
```

---

## Actualizar

Desde la carpeta donde clonaste el repo:

```bash
git pull
make install        # macOS / Linux
# o en Windows:
go install .\cmd\devflow
```

## Desinstalar

macOS / Linux:

```bash
cd /ruta/a/devflow
make uninstall
```

Windows:

```powershell
Remove-Item "$((go env GOPATH))\bin\devflow.exe"
```

Para limpiar también los datos:

- macOS: `rm -rf "$HOME/Library/Application Support/devflow"`
- Windows: `Remove-Item -Recurse "$env:APPDATA\devflow"`
