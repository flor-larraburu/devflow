# Configuración

`ragit` se configura mediante un único archivo YAML por usuario.

## Ubicación del archivo

`ragit` usa `os.UserConfigDir()`:

| SO       | Ruta                                                        |
|----------|-------------------------------------------------------------|
| macOS    | `~/Library/Application Support/ragit/config.yaml`           |
| Linux    | `~/.config/ragit/config.yaml` (o `$XDG_CONFIG_HOME/ragit/`) |
| Windows  | `%APPDATA%\ragit\config.yaml`                               |

Para saber la ruta exacta en tu equipo:

```bash
ragit doctor
```

Si el archivo no existe, cualquier comando que necesite configuración muestra un ejemplo completo listo para copiar y pegar.

## Directorio de datos

Estado persistente del tracker, pendientes de imputar y stacks:

| SO       | Ruta                                                        |
|----------|-------------------------------------------------------------|
| macOS    | `~/Library/Application Support/ragit/data/`                 |
| Linux    | `~/.config/ragit/data/`                                     |
| Windows  | `%APPDATA%\ragit\data\`                                     |

Archivos que se generan:

- `state.json` — sesión activa del tracker.
- `pending.json` — worklogs que no se han podido imputar a Jira todavía.
- `time_log.json` — historial de imputaciones (para `status` / `log`).
- `stack.json` — árbol de ramas apiladas por repo.

## Ejemplo completo comentado

```yaml
gitlab:
  host: https://gitlab.miempresa.com     # sin barra final
  token: glpat-xxxxxxxxxxxxxxxxxxxx      # PAT con scope 'api'

# Opcional — sólo necesario para los comandos que integran con Jira
# (status / log / stop / restart / pending / sync, mr ready, push --jira…).
jira:
  url: https://miempresa.atlassian.net
  user: yo@empresa.com
  token: ATATT...                        # API token de Jira
  statuses:
    in_progress: "En progreso"           # se aplica al hacer checkout a una rama con key
    in_review: "En revisión"             # se aplica con 'ragit mr ready'
    in_review_draft: ""                  # se aplica con 'ragit push --jira' (opcional)
    done: "Hecho"

defaults:
  remote: origin
  target_branch: develop
  branch_pattern: '^(feature|fix|chore)/([A-Z]+-[0-9]+)-.*$'

tracker:
  min_track_minutes: 2                   # sesiones más cortas no se imputan
  idle_threshold_minutes: 60             # inactividad que se descuenta

stale:
  hours: 48                              # umbral para 'ragit stale'
  notify_channel: ""                     # ver notifications.md
```

## Campos

### `gitlab` (obligatorio)

| Campo   | Descripción |
|---------|-------------|
| `host`  | URL raíz de GitLab (sin `/api/v4`, sin barra final). |
| `token` | Personal Access Token con scope **`api`**. Créalo en *User Settings → Access Tokens*. |

### `jira` (opcional)

Si no se define, todos los comandos siguen funcionando salvo:

- `ragit stop`, `ragit restart`, `ragit status`, `ragit log`, `ragit pending`, `ragit sync`
- `ragit mr ready`
- `ragit push --jira` (o auto-Jira si la rama coincide con `branch_pattern`)

| Campo             | Descripción |
|-------------------|-------------|
| `url`             | URL base de Jira. |
| `user`            | Email de la cuenta. |
| `token`           | API token de Jira (Atlassian Cloud: *Manage Account → Security → API tokens*). |
| `statuses.*`      | Nombres exactos de las transiciones en el workflow de tu proyecto. Los vacíos se ignoran. |

### `defaults`

| Campo            | Valor por defecto | Descripción |
|------------------|-------------------|-------------|
| `remote`         | `origin`          | Remote de git a usar en `push` / `publish`. |
| `target_branch`  | `develop`         | Rama destino por defecto para las MRs. |
| `branch_pattern` | `^(feature\|fix\|chore)/([A-Z]+-[0-9]+)-.*$` | Regex para extraer la key de Jira del nombre de la rama. |

`branch_pattern` debe capturar la key en el **segundo grupo** (`([A-Z]+-[0-9]+)`). Ejemplos que casan con el pattern por defecto:

- `feature/QMS-123-nuevo-boton` → `QMS-123`
- `fix/PLAT-42-arreglar-login` → `PLAT-42`

### `tracker`

| Campo                    | Default | Descripción |
|--------------------------|---------|-------------|
| `min_track_minutes`      | `2`     | Sesiones más cortas no se imputan. |
| `idle_threshold_minutes` | `60`    | Máximo de tiempo entre commits para considerarlo trabajo continuo. |

### `stale`

| Campo            | Default | Descripción |
|------------------|---------|-------------|
| `hours`          | `48`    | Umbral (horas) para marcar una MR como obsoleta. |
| `notify_channel` | `""`    | URL de Slack/Teams o `smtp:...`. Ver [notifications.md](./notifications.md). |

## Variables de entorno

| Variable         | Efecto |
|------------------|--------|
| `RAGIT_DISABLED` | Si está definida (a cualquier valor), los git hooks no llaman a `ragit`. Útil para operaciones puntuales que no deben trackearse. |

Ejemplo:

```bash
RAGIT_DISABLED=1 git checkout main
```

## Buenas prácticas de seguridad

- **No** subas `config.yaml` a ningún repo.
- Crea el PAT de GitLab con la caducidad más corta que te permita tu política.
- Rota el token Jira cuando cambies de portátil.
