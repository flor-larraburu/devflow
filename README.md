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

### 1. Instala y compila

```bash
brew install go
git clone <url-del-repo> ~/dev/ragit
cd ~/dev/ragit
make install
```

Guía detallada en [`docs/installation.md`](./docs/installation.md).

### 2. Añade `GOPATH/bin` al `PATH` (solo la primera vez)

**macOS / Linux**

```bash
echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

### 3. Activa ragit en cada repo

```bash
cd /ruta/al/repo
ragit hooks install
```

La primera vez te pedirá los tokens uno a uno y creará la config global automáticamente:

```
✔ post-checkout — instalado
✔ post-commit   — instalado

⚠ GitLab no está configurado. ¿Configurarlo ahora? (S/n): s
  URL de GitLab: https://gitlab.miempresa.com
  Token (glpat-...): ········
  ✔ GitLab guardado.

ℹ Jira no está configurado (opcional). ¿Configurarlo ahora? (s/N): s
  URL de Jira: https://miempresa.atlassian.net
  Email: yo@empresa.com
  Token (ATATT...): ········
  ✔ Jira guardado.
```

**En los repos siguientes ya no vuelve a pedir nada** — los tokens están guardados en la config global.

### 4. Verifica

```bash
ragit doctor   # debe mostrar ✓ en GitLab API, Jira API y hooks
```

---

## Flujo de trabajo

```bash
ragit stack new feature/QMS-123-nuevo-boton
# ... trabajas y haces commits normalmente ...
ragit push          # git push + crea MR contra develop
ragit mr ready      # cuando esté lista para review
ragit status        # tiempo de hoy y sesión activa
ragit stop          # pausa el timer e imputa a Jira
```

---

## ¿Dónde se guarda la config?

La config es global por usuario — vive fuera de cualquier repo y nunca se sube a git:

| SO      | Ruta                                              |
| ------- | ------------------------------------------------- |
| macOS   | `~/Library/Application Support/ragit/config.yaml` |
| Linux   | `~/.config/ragit/config.yaml`                     |
| Windows | `%APPDATA%\ragit\config.yaml`                     |

Si prefieres crearla a mano o ajustar opciones avanzadas (branch pattern, idle threshold, stale…): [`docs/configuration.md`](./docs/configuration.md).

---

## Documentación

| Documento                                              | Descripción                                                     |
| ------------------------------------------------------ | --------------------------------------------------------------- |
| [`docs/installation.md`](./docs/installation.md)       | Instalación en macOS y Windows, actualización y desinstalación. |
| [`docs/configuration.md`](./docs/configuration.md)     | `config.yaml`, tokens, Jira y ubicación de datos.               |
| [`docs/commands.md`](./docs/commands.md)               | Referencia completa de comandos y flags.                        |
| [`docs/hooks.md`](./docs/hooks.md)                     | Git hooks y tracker de tiempo.                                  |
| [`docs/stack.md`](./docs/stack.md)                     | Ramas apiladas (`stack new / list / update`).                   |
| [`docs/notifications.md`](./docs/notifications.md)     | Slack, Teams y SMTP para MRs obsoletas.                         |
| [`docs/troubleshooting.md`](./docs/troubleshooting.md) | Problemas frecuentes y soluciones.                              |

---

## Resumen de comandos

| Comando                                  | Descripción                                                        |
| ---------------------------------------- | ------------------------------------------------------------------ |
| `ragit push`                             | `git push` + crea MR hacia la rama destino.                        |
| `ragit publish`                          | `git push --set-upstream` de la rama actual.                       |
| `ragit get -t <rama>`                    | Trae `<rama>` y la mergea en la actual.                            |
| `ragit mr ready`                         | Quita el prefijo _Draft_ de la MR y transita Jira a "en revisión". |
| `ragit mrs`                              | Lista las MRs abiertas del proyecto.                               |
| `ragit stale [--notify]`                 | MRs sin actividad más allá del umbral.                             |
| `ragit stack new / list / update`        | Ramas apiladas.                                                    |
| `ragit status`                           | Tiempo de hoy y sesión activa.                                     |
| `ragit log`                              | Resumen semanal por tarea.                                         |
| `ragit stop` / `ragit restart`           | Pausa / reanuda el timer.                                          |
| `ragit pending [--retry]` / `ragit sync` | Worklogs pendientes de imputar.                                    |
| `ragit hooks install`                    | Instala los git hooks del tracker.                                 |
| `ragit doctor`                           | Chequeo integral de configuración, conectividad y estado.          |

Detalle de flags y ejemplos en [`docs/commands.md`](./docs/commands.md).

---

## Contribuir

- Desarrollo: `make build` (compila en `bin/ragit`), `make test`, `make lint`, `make tidy`.
- El módulo Go es `ragit`, entrypoint en `cmd/ragit`.
- Antes de abrir una MR: `make test && make lint`.

## Licencia

Uso interno.
