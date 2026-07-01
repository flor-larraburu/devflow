# ragit

Wrapper de `git` para crear y gestionar Merge Requests en un **GitLab on-prem**, con integración opcional con **Jira** (tracking de tiempo, transiciones de estado, worklogs) y soporte para **stacked MRs** y **notificaciones** de MRs obsoletas.

```
ragit push        # git push + crea MR
ragit mr ready    # quita el Draft y transita a "en revisión"
ragit status      # tiempo de hoy y sesión activa del tracker
ragit doctor      # chequeo integral de configuración
```

---

## Getting started

### 1. Instala Go 1.26+ y clona el repo

```bash
# macOS
brew install go
git clone <url-del-repo> ~/dev/ragit
cd ~/dev/ragit
make install
```

En Windows: `winget install --id GoLang.Go` + `go install .\cmd\ragit`. Instrucciones detalladas para ambos sistemas en [`docs/installation.md`](./docs/installation.md).

### 2. Añade `GOPATH/bin` al `PATH`

```bash
export PATH="$(go env GOPATH)/bin:$PATH"      # ~/.zshrc o ~/.bashrc
```

### 3. Crea `config.yaml`

Ubicación:

- **macOS** — `~/Library/Application Support/ragit/config.yaml`
- **Linux** — `~/.config/ragit/config.yaml`
- **Windows** — `%APPDATA%\ragit\config.yaml`

Contenido mínimo:

```yaml
gitlab:
  host: https://gitlab.miempresa.com
  token: glpat-xxxxxxxxxxxxxxxxxxxx     # PAT con scope 'api'

defaults:
  remote: origin
  target_branch: develop
```

Opciones completas (Jira, tracker, stale, notificaciones) en [`docs/configuration.md`](./docs/configuration.md).

### 4. Instala los hooks en cada repo (opcional)

```bash
cd /ruta/al/repo
ragit hooks install
```

### 5. Verifica

```bash
ragit doctor
```

Debería reportar `✓ Todo OK`.

### 6. Úsalo

```bash
git checkout -b feature/QMS-123-nuevo-boton
# ... trabajas y commits ...
ragit push          # push + crea MR contra develop
ragit mr ready      # cuando esté lista para review
```

---

## Documentación

La documentación completa está en la carpeta [`docs/`](./docs/).

| Documento | Descripción |
|-----------|-------------|
| [`docs/README.md`](./docs/README.md) | Índice general de la documentación. |
| [`docs/installation.md`](./docs/installation.md) | Instalación paso a paso en **macOS** y **Windows**, actualización y desinstalación. |
| [`docs/configuration.md`](./docs/configuration.md) | Archivo `config.yaml`, Jira, variables de entorno y ubicación de datos. |
| [`docs/commands.md`](./docs/commands.md) | Referencia completa de todos los comandos y flags. |
| [`docs/hooks.md`](./docs/hooks.md) | Git hooks y funcionamiento del tracker de tiempo. |
| [`docs/stack.md`](./docs/stack.md) | Ramas apiladas (`stack new / list / update`). |
| [`docs/notifications.md`](./docs/notifications.md) | Slack, Teams y SMTP para MRs obsoletas. |
| [`docs/troubleshooting.md`](./docs/troubleshooting.md) | Problemas frecuentes y cómo resolverlos. |

---

## Resumen de comandos

| Comando | Descripción |
|---------|-------------|
| `ragit push` | `git push` + crea MR hacia la rama destino. |
| `ragit publish` | `git push --set-upstream` de la rama actual. |
| `ragit get -t <rama>` | Trae `<rama>` y la mergea en la actual. |
| `ragit mr ready` | Quita el prefijo *Draft* de la MR y transita Jira a "en revisión". |
| `ragit mrs` | Lista las MRs abiertas del proyecto. |
| `ragit stale [--notify]` | MRs sin actividad más allá del umbral. |
| `ragit stack new / list / update` | Ramas apiladas. |
| `ragit status` | Tiempo de hoy y sesión activa. |
| `ragit log` | Resumen semanal por tarea. |
| `ragit stop` / `ragit restart` | Pausa / reanuda el timer. |
| `ragit pending [--retry]` / `ragit sync` | Worklogs pendientes de imputar. |
| `ragit hooks install` | Instala los git hooks del tracker. |
| `ragit doctor` | Chequeo integral de configuración, conectividad y estado. |

Detalle de flags y ejemplos en [`docs/commands.md`](./docs/commands.md).

---

## Contribuir

- Desarrollo: `make build` (compila en `bin/ragit`), `make test`, `make lint`, `make tidy`.
- El módulo Go es `ragit`, entrypoint en `cmd/ragit`.
- Antes de abrir una MR: `make test && make lint`.

## Licencia

Uso interno.
