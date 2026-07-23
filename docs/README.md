# Documentación de `devflow`

`devflow` es un wrapper de `git` pensado para trabajar contra un GitLab on-prem y (opcionalmente) contra Jira: crea Merge Requests, imputa tiempo automáticamente, gestiona ramas apiladas y envía notificaciones de MRs obsoletas.

Esta carpeta contiene la documentación completa del proyecto.

## Tabla de contenidos

| Documento | Descripción |
|-----------|-------------|
| [Instalación](./installation.md) | Requisitos, instalación en **macOS** y **Windows**, actualización y desinstalación. |
| [Configuración](./configuration.md) | Archivo `config.yaml`, integración con Jira, ubicación de datos y variables de entorno. |
| [Comandos](./commands.md) | Referencia completa de todos los comandos y flags. |
| [Git hooks y tracking](./hooks.md) | Cómo se instalan los hooks `post-checkout` / `post-commit` y cómo funciona el tracker. |
| [Stacked MRs](./stack.md) | Trabajar con ramas apiladas (`stack new / list / update`). |
| [Notificaciones](./notifications.md) | Configurar Slack, Teams y SMTP para MRs obsoletas. |
| [Troubleshooting](./troubleshooting.md) | Problemas frecuentes y cómo resolverlos. |

## Índice rápido de comandos

| Comando | Para qué sirve |
|---------|----------------|
| `devflow push` | `git push` + crear MR hacia la rama destino. |
| `devflow publish` | `git push --set-upstream` de la rama actual. |
| `devflow get -t <rama>` | Trae `<rama>` y la mergea en la actual (con stash automático). |
| `devflow mr ready` | Quita el prefijo *Draft* de la MR de la rama actual. |
| `devflow mrs` | Lista todas las MRs abiertas del proyecto. |
| `devflow stale [--notify]` | MRs sin actividad más allá del umbral configurado. |
| `devflow stack new/list/update` | Ramas apiladas. |
| `devflow status` | Tiempo de hoy + sesión activa. |
| `devflow log` | Resumen de horas de la semana. |
| `devflow stop` / `devflow restart` | Pausa / reanuda el timer. |
| `devflow pending [--retry]` | Worklogs pendientes de imputar. |
| `devflow sync` | Fuerza la sincronización con Jira. |
| `devflow hooks install` | Instala los git hooks del tracker. |
| `devflow doctor` | Chequeo de configuración, conectividad y estado. |

> Detalle completo con flags y ejemplos en [commands.md](./commands.md).
