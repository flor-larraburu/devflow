# ragit

Wrapper de `git` para automatizar el flujo de ramas del equipo: hace `git push`
y crea una **Merge Request** en GitLab on-prem hacia la rama destino que indiques.
Opcionalmente integra **Jira** (issues + worklogs + transiciones), **stacked
MRs**, **time tracking automático por rama** vía git hooks y notificación de
**MRs obsoletas** a Slack/Teams/SMTP.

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

### 4. (Opcional) Instalar los git hooks en un repo

Para que el time tracking arranque/pare solo al hacer `git checkout` o
`git commit`, instala los hooks una vez por repo:

```bash
cd ~/proyectos/mi-repo
ragit hooks install
```

Los hooks se ejecutan sólo si `ragit` está en el `PATH` y nunca bloquean
operaciones de git. Para desactivarlos puntualmente: `export RAGIT_DISABLED=1`.

## Configuración

Crea el archivo `~/.config/ragit/config.yaml` (en macOS:
`~/Library/Application Support/ragit/config.yaml`):

```yaml
gitlab:
  host: https://gitlab.miempresa.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx

# Necesario para Jira / tracker / mr ready / push --jira
jira:
  url: https://miempresa.atlassian.net
  user: yo@empresa.com
  token: ATATT...
  statuses:
    in_progress: "En progreso"
    in_review: "En revisión"
    in_review_draft: ""   # vacío = no transicionar al crear draft
    done: "Hecho"

defaults:
  remote: origin
  target_branch: develop
  branch_pattern: '^(feature|fix|chore)/([A-Z]+-[0-9]+)-.*$'

tracker:
  min_track_minutes: 2
  idle_threshold_minutes: 60

stale:
  hours: 48
  notify_channel: ""   # https://hooks.slack.com/... | https://*.webhook.office.com/... | smtp:host:port:user:pwd:to
```

El token de GitLab debe ser un Personal Access Token con scope `api`.
La sección `jira` es **opcional**: si no la rellenas, `ragit push`, `get` y
`doctor` siguen funcionando exactamente igual; sólo se desactivan los comandos
que requieren Jira (tracker, `mr ready`, transiciones).

El estado del tracker (sesiones, pendientes, log, stack) se guarda en
`~/Library/Application Support/ragit/data/` (macOS) o
`~/.config/ragit/data/` (Linux).

## Comandos

### Crear / mergear MRs

```bash
ragit push                            # rama actual → defaults.target_branch
ragit push -t develop                 # destino explícito
ragit push -b feature/QMS-123-x -t develop
ragit push --jira                     # genera título "Draft: [QMS-123] resumen"
                                      # + descripción desde Jira (auto si la
                                      # rama matchea branch_pattern y hay
                                      # jira configurada)
ragit push -t develop --merge         # crea + mergea si no hay conflictos
ragit mr ready                        # quita el "Draft:" y transiciona a in_review
ragit mrs                             # lista MRs abiertas con reviewer/inactividad
ragit get -t develop                  # trae target y la mergea localmente
```

### Stacked MRs (ramas encadenadas)

```bash
ragit stack new feature/QMS-124-permisos    # crea la rama apilada sobre la actual
ragit stack list                            # árbol del repo actual
ragit stack update develop                  # tras mergear 'develop',
                                            # actualiza hijas (target + merge)
```

### Time tracking + Jira (necesita hooks instalados)

Cuando haces `git checkout feature/QMS-123-foo`, el hook arranca un cronómetro
para `QMS-123`. Cada `git commit` guarda un parcial (anti-pérdida). Al hacer
`git checkout` a otra rama, **imputa** automáticamente el tiempo trabajado como
worklog en Jira y, si está configurado, transiciona la issue.

Si Jira está caído o el token falla, el worklog se guarda en
`data/pending.json` y se reintenta automáticamente en el siguiente
checkout/commit, o manualmente con `ragit sync` / `ragit pending --retry`.

```bash
ragit status            # tiempo de hoy + sesión activa
ragit log               # resumen de la semana actual
ragit stop              # pausa el timer e imputa lo acumulado
ragit restart           # reanuda el timer pausado
ragit pending           # lista worklogs pendientes
ragit pending --retry   # los reintenta ahora
ragit sync              # ídem (silencioso en éxito)
```

**Detección de inactividad**: si pasas más de `idle_threshold_minutes` sin
hacer `commit` ni invocar `status/log`, al hacer `stop` se descarta el tramo
muerto. Cada `commit` y cada `status/log` actualiza el latido.

### MRs obsoletas

```bash
ragit stale                # lista MRs sin actividad > stale.hours
ragit stale --notify       # además envía notificación al canal configurado
```

El campo `stale.notify_channel` autodetecta el backend:
- URL con `hooks.slack.com` → Slack webhook
- URL con `*.webhook.office.com` → Teams (MessageCard)
- `smtp:host:port:user:password:to` → email plano

### Diagnóstico

```bash
ragit doctor    # comprueba config, token de GitLab (scopes/expiración),
                # conectividad Jira/GitLab, hooks, datos, worklogs
                # pendientes y sesión activa
```

### Convención de ramas

El extractor de Jira key usa `defaults.branch_pattern`. Por defecto reconoce:

```
feature/QMS-123-loquesea     → QMS-123
fix/AB-9-null-pointer        → AB-9
chore/PEOIT-314-deps         → PEOIT-314
hotfix/QMS-1-x               → QMS-1   (fallback, sin prefijo)
```

Si tu rama no encaja, el tracker simplemente no arranca y `--jira` falla con
un mensaje claro.

### Desactivar temporalmente

```bash
export RAGIT_DISABLED=1     # desactiva los hooks en esta shell
git commit --no-verify      # bypass para un commit concreto
```

## Alias `git mr-push`

Si prefieres invocarlo como subcomando de git:

```bash
git config --global alias.mr-push '!ragit push'
git mr-push --target develop
```

## Flags de `ragit push`

| Flag                     | Descripción                                              |
|--------------------------|----------------------------------------------------------|
| `-t, --target`           | Rama destino (default: `defaults.target_branch`).        |
| `-r, --remote`           | Remote de git a usar (default: el de la config).         |
| `-b, --branch`           | Crea esta rama nueva desde HEAD, hace checkout, la pushea y la usa como source de la MR. Falla si ya existe local o remotamente. La rama original se queda intacta. |
| `-d, --description`      | Descripción literal de la MR.                            |
| `-F, --description-file` | Lee la descripción desde un archivo. Mutuamente excluyente con `-d`. |
| `--jira`                 | Fuerza generar título `Draft: [KEY] resumen` + descripción desde Jira y crea la MR como draft, registra en el stack y transiciona la issue a `in_review_draft` si está configurado. Se activa automáticamente si la rama matchea `branch_pattern` y hay `jira` configurado (y no pasaste `-d`/`-F`). |
| `--merge`                | Tras crear la MR, espera la mergeabilidad y la mergea si no hay conflictos. |
| `--no-delete`            | Sólo con `--merge`: fuerza a que GitLab no marque el check de "borrar rama origen". |

## Troubleshooting

- **`no se encontró la configuración en …`**: crea el archivo de configuración.
- **`gitlab … -> 401`**: el token no es válido o no tiene scope `api`.
- **`gitlab … -> 404`**: el `host` de la config no coincide con la URL del
  remote, o el token no tiene acceso al proyecto.
- **`ya existe una MR abierta …`**: ya hay una MR para esa combinación; usa
  la URL que se imprime para abrirla.
- **`jira no está configurado`**: completa la sección `jira` del YAML; los
  comandos `push --jira`, `mr ready`, `status`, `log`, `stop`, `restart`,
  `pending`, `sync` y los hooks la necesitan.
- **Worklogs pendientes acumulándose**: ejecuta `ragit doctor` y
  `ragit pending --retry` — suele ser por token de Jira expirado.
- **Hooks no se ejecutan**: comprueba que `ragit` está en el `PATH` de la
  shell que abre git (`command -v ragit`).

## Desarrollo

```bash
make test    # tests unitarios
make lint    # go vet
make build
```
