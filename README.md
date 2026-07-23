# DevFlow

CLI profesional para gestión de Merge Requests en GitLab con tracking de tiempo en Jira.

## Características

- Crear MRs desde la terminal con un solo comando
- Time tracking automático con hooks de Git
- Imputación a Jira con worklog automático
- Gestión de ramas apiladas (stacked PRs)
- Notificaciones de MRs obsoletas a Slack/Teams/Email
- Configuración guiada interactiva

```bash
devflow push        # git push + crea MR
devflow mr ready    # quita el Draft y transita a "en revisión"
devflow status      # tiempo de hoy y sesión activa del tracker
devflow doctor      # chequeo integral de configuración
```

---

## Instalación Rápida

```bash
git clone https://github.com/tu-usuario/devflow.git
cd devflow
make install
```

Esto ejecutará el instalador interactivo que te guiará a través de la configuración.

### Instalación Manual

```bash
brew install go
git clone https://github.com/tu-usuario/devflow.git ~/dev/devflow
cd ~/dev/devflow
make install-quick
devflow init
```

Guía detallada en [`docs/installation.md`](./docs/installation.md).

### 2. Añade `GOPATH/bin` al `PATH` (solo la primera vez)

**macOS / Linux**

```bash
echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

### 3. Activa devflow en cada repo

```bash
cd /ruta/al/repo
devflow hooks install
```

La primera vez te pedirá los tokens uno a uno y creará la config global automáticamente:

```
✔ post-checkout — instalado
✔ post-commit   — instalado

⚠ GitLab no está configurado. ¿Configurarlo ahora? (S/n): s
  URL de GitLab: https://gitlab.example.com
  Token (glpat-...): ········
  ✔ GitLab guardado.

ℹ Jira no está configurado (opcional). ¿Configurarlo ahora? (s/N): s
  URL de Jira: https://your-company.atlassian.net
  Email: user@example.com
  Token (ATATT...): ········
  ✔ Jira guardado.
```

**En los repos siguientes ya no vuelve a pedir nada** — los tokens están guardados en la config global.

### 4. Verifica

```bash
devflow doctor   # debe mostrar ✓ en GitLab API, Jira API y hooks
```

---

## Flujo de trabajo

```bash
devflow stack new feature/QMS-123-nuevo-boton
# ... trabajas y haces commits normalmente ...
devflow push          # git push + crea MR contra develop
devflow mr ready      # cuando esté lista para review
devflow status        # tiempo de hoy y sesión activa
devflow stop          # pausa el timer e imputa a Jira
```

---

## ¿Dónde se guarda la config?

La config es global por usuario — vive fuera de cualquier repo y nunca se sube a git:

| SO      | Ruta                                              |
| ------- | ------------------------------------------------- |
| macOS   | `~/Library/Application Support/devflow/config.yaml` |
| Linux   | `~/.config/devflow/config.yaml`                     |
| Windows | `%APPDATA%\devflow\config.yaml`                     |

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
| `devflow push`                             | `git push` + crea MR hacia la rama destino.                        |
| `devflow publish`                          | `git push --set-upstream` de la rama actual.                       |
| `devflow get -t <rama>`                    | Trae `<rama>` y la mergea en la actual.                            |
| `devflow mr ready`                         | Quita el prefijo _Draft_ de la MR y transita Jira a "en revisión". |
| `devflow mrs`                              | Lista las MRs abiertas del proyecto.                               |
| `devflow stale [--notify]`                 | MRs sin actividad más allá del umbral.                             |
| `devflow stack new / list / update`        | Ramas apiladas.                                                    |
| `devflow status`                           | Tiempo de hoy y sesión activa.                                     |
| `devflow log`                              | Resumen semanal por tarea.                                         |
| `devflow stop` / `devflow restart`           | Pausa / reanuda el timer.                                          |
| `devflow pending [--retry]` / `devflow sync` | Worklogs pendientes de imputar.                                    |
| `devflow hooks install`                    | Instala los git hooks del tracker.                                 |
| `devflow doctor`                           | Chequeo integral de configuración, conectividad y estado.          |

Detalle de flags y ejemplos en [`docs/commands.md`](./docs/commands.md).

---

## Contribuir

- Desarrollo: `make build` (compila en `bin/devflow`), `make test`, `make lint`, `make tidy`.
- El módulo Go es `devflow`, entrypoint en `cmd/devflow`.
- Antes de abrir una MR: `make test && make lint`.
- Build multiplataforma: `make build-all` genera binarios para macOS, Linux y Windows.

## Licencia

MIT License - ver [LICENSE](./LICENSE) para más detalles.
