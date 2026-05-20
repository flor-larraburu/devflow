# ragit

Wrapper de `git` para automatizar el flujo de ramas del equipo: hace `git push`
y crea una **Merge Request** en GitLab on-prem hacia la rama destino que indiques.

## Instalación

### 1. Instalar Go (si no lo tienes)

- **macOS (Homebrew)**: `brew install go`
- **macOS / Linux / Windows**: descarga el instalador oficial desde
  <https://go.dev/dl/> y sigue las instrucciones.
- Verifica: `go version` (necesitas Go 1.22+).

### 2. Añadir el bin de Go al `PATH`

`go install` deja los binarios en `$(go env GOPATH)/bin` (por defecto
`~/go/bin`). Necesitas tener ese directorio en tu `PATH` para invocar `ragit`
desde cualquier sitio. Añade esta línea a tu shell rc (`~/.zshrc`, `~/.bashrc`,
etc.):

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

Recarga la shell (`source ~/.zshrc`) o abre una terminal nueva. Comprueba con:

```bash
echo $PATH | tr ':' '\n' | grep "$(go env GOPATH)/bin"
```

### 3. Instalar `ragit`

```bash
git clone <este-repo> ragit && cd ragit
make install     # ejecuta `go install ./cmd/ragit`
```

El Makefile imprime al final si el binario quedó en tu `PATH` o no.
Para desinstalar: `make uninstall`. Para compilar sin instalar: `make build`
(genera `./bin/ragit`).

## Configuración

Crea el archivo `~/.config/ragit/config.yaml` (en macOS:
`~/Library/Application Support/ragit/config.yaml`):

```yaml
gitlab:
  host: https://gitlab.miempresa.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx
defaults:
  remote: origin
```

El token debe ser un Personal Access Token con scope `api`.

## Uso

Desde cualquier repo cuyo remote `origin` apunte a tu GitLab:

```bash
ragit push --target develop
```

El comando:

1. Hace `git push` de la rama actual al remote (con `-u` si hace falta).
2. Detecta el proyecto leyendo la URL del remote `origin`.
3. Comprueba si ya existe una MR abierta `rama-actual → target`. Si existe,
   falla mostrando su URL.
4. Crea la MR usando como título el subject del último commit.
5. Imprime la URL de la MR creada.

### Alias `git mr-push`

Si prefieres invocarlo como subcomando de git:

```bash
git config --global alias.mr-push '!ragit push'
git mr-push --target develop
```

### Comprobar el token

```bash
ragit check
```

Llama a `/user` para validar que el token funciona y a
`/personal_access_tokens/self` (GitLab 16+) para comprobar que tiene el scope
`api` y no está revocado/expirado. En GitLab < 16 no se pueden verificar los
scopes automáticamente y se muestra un aviso.

### Flags

| Flag             | Descripción                                              |
|------------------|----------------------------------------------------------|
| `-t, --target`   | Rama destino de la MR (requerido).                       |
| `-r, --remote`   | Remote de git a usar (default: el de la config).         |
| `-b, --branch`   | Crea esta rama nueva desde HEAD, hace checkout, la pushea y la usa como source de la MR. Falla si ya existe local o remotamente. La rama original se queda intacta. |
| `-d, --description` | Descripción de la MR.                                |
| `-F, --description-file` | Lee la descripción de la MR desde un archivo (útil para descripciones largas/multilínea). Mutuamente excluyente con `-d`. |
| `--merge`        | Tras crear la MR, espera a que GitLab calcule la mergeabilidad y la mergea automáticamente si no hay conflictos. Si hay conflictos o está bloqueada (pipeline, aprobaciones, draft…), falla con un mensaje y la MR queda abierta. |
| `--no-delete`    | Sólo con `--merge`: al mergear, fuerza a que GitLab **no** marque el check de "borrar rama origen", aunque la MR lo tuviera activado por defecto. |

## Troubleshooting

- **`no se encontró la configuración en …`**: crea el archivo del paso anterior.
- **`gitlab … -> 401`**: el token no es válido o no tiene scope `api`.
- **`gitlab … -> 404`**: el `host` de la config no coincide con la URL del
  remote, o el token no tiene acceso al proyecto.
- **`ya existe una MR abierta …`**: ya hay una MR para esa combinación; usa la URL
  que se imprime para abrirla.

## Desarrollo

```bash
make test    # tests unitarios
make lint    # go vet
make build
```

## Fuera de alcance (por ahora)

- Descripción / labels / assignees / reviewers / milestones.
- Modo draft, squash, remove_source_branch.
- Keyring del SO o variables de entorno para el token.
- Modo interactivo cuando ya existe una MR.

Hola!! :)
