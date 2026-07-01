# Referencia de comandos

Convención de este documento: los comandos se ejecutan **dentro de un repo git** salvo indicación contraria.

Ayuda embebida:

```bash
ragit --help
ragit <comando> --help
```

---

## `ragit push`

`git push` de la rama actual + creación de la MR hacia la rama destino.

### Flags

| Flag | Alias | Default | Descripción |
|------|-------|---------|-------------|
| `--target`           | `-t` | `defaults.target_branch` | Rama destino de la MR. |
| `--remote`           | `-r` | `defaults.remote` | Remote de git. |
| `--branch`           | `-b` |  | Crea esta rama nueva desde HEAD, hace checkout y la usa como *source*. |
| `--description`      | `-d` |  | Descripción de la MR. |
| `--description-file` | `-F` |  | Lee la descripción desde un archivo (útil para textos largos). |
| `--merge`            |      | `false` | Espera mergeabilidad y mergea automáticamente. |
| `--no-delete`        |      | `false` | Sólo con `--merge`: no borra la rama origen. |
| `--jira`             |      | `false` | Fuerza título/descripción a partir de la issue de Jira; crea la MR como *Draft* y transita a `in_review_draft`. |

### Comportamiento

- Si la rama coincide con `branch_pattern` **y** Jira está configurado **y** no se pasa `--description`, se activa el modo Jira automáticamente.
- Si hay una MR abierta para el par `source → target`, se falla con un mensaje que incluye la URL existente.
- El título por defecto es el subject del último commit.
- Si la rama está registrada en un stack, la descripción incluye enlace a la MR padre.

### Ejemplos

```bash
# push + MR contra develop
ragit push

# push contra main
ragit push -t main

# crear rama y MR en un solo paso
ragit push -b feature/QMS-123-nuevo-boton

# push, esperar mergeabilidad y mergear
ragit push --merge

# descripción larga desde archivo
ragit push -F ./MR.md
```

---

## `ragit publish`

Alias amigable para `git push --set-upstream <remote> <rama-actual>`.

### Flags

| Flag | Alias | Default | Descripción |
|------|-------|---------|-------------|
| `--remote` | `-r` | `origin` | Remote al que publicar. |

```bash
ragit publish
ragit publish -r upstream
```

---

## `ragit get`

Trae los cambios de una rama y los mergea en la actual. Hace *stash* automático de los cambios locales y los restaura al final.

### Flags

| Flag | Alias | Requerido | Descripción |
|------|-------|-----------|-------------|
| `--target` | `-t` | ✅ | Rama a traer y mergear. |

Flujo:

1. `git stash` si hay cambios locales.
2. `git checkout <target>` + `git pull`.
3. Vuelve a la rama original.
4. `git merge <target>`.
5. `git stash pop`.

```bash
ragit get -t develop
```

---

## `ragit mr ready`

Quita el prefijo `Draft:` de la MR abierta de la rama actual y transita la tarea Jira a `statuses.in_review` (si Jira está configurado y la key es detectable).

```bash
ragit mr ready
```

---

## `ragit mrs`

Lista todas las MRs abiertas del proyecto detectado por el remote de la config.

Muestra: iid, título, estado, reviewer principal e inactividad (desde la última nota/actividad).

```bash
ragit mrs
```

---

## `ragit stale`

Lista las MRs sin actividad más allá de `stale.hours`.

### Flags

| Flag | Default | Descripción |
|------|---------|-------------|
| `--notify` | `false` | Envía la lista al canal `stale.notify_channel`. |

```bash
ragit stale
ragit stale --notify
```

Ver [notifications.md](./notifications.md) para configurar el canal.

---

## `ragit stack`

Gestión de ramas apiladas. Ver [stack.md](./stack.md) para la guía completa.

| Sub-comando | Descripción |
|-------------|-------------|
| `ragit stack new <rama>`    | Crea `<rama>` desde la actual, hace checkout y la registra apilada. |
| `ragit stack list`          | Muestra el árbol de ramas apiladas del repo actual. |
| `ragit stack update <rama>` | Tras mergear `<rama>`, cambia el target de sus hijas al target por defecto y las mergea. |

---

## Tracker de tiempo

Estos comandos requieren Jira configurado para imputar; sin él, todo se acumula en `pending.json`.

### `ragit status`

Muestra el tiempo acumulado **hoy** por tarea y la sesión activa.

```bash
ragit status
```

### `ragit log`

Resumen de horas por tarea de la **semana actual** con total.

```bash
ragit log
```

### `ragit stop`

Pausa el timer e imputa lo acumulado a Jira. Si la sesión dura menos de 1 minuto, no se imputa.

```bash
ragit stop
```

### `ragit restart`

Reanuda el timer pausado.

```bash
ragit restart
```

### `ragit pending`

Lista los worklogs guardados que aún no se han imputado a Jira.

| Flag | Default | Descripción |
|------|---------|-------------|
| `--retry` | `false` | Intenta imputar todos los pendientes ahora. |

```bash
ragit pending
ragit pending --retry
```

### `ragit sync`

Alias operativo para reintentar la imputación de pendientes. Se recomienda si has estado sin red.

```bash
ragit sync
```

---

## Git hooks

Ver [hooks.md](./hooks.md) para el detalle.

### `ragit hooks install`

Instala los hooks `post-checkout` y `post-commit` en el repo actual (o en el que indiques con `--repo`). Si ya existían hooks propios, `ragit` los concatena preservando el contenido previo.

| Flag | Default | Descripción |
|------|---------|-------------|
| `--repo` | (repo actual) | Ruta al repo destino. |

```bash
ragit hooks install
ragit hooks install --repo ~/dev/otro-repo
```

Para desactivar temporalmente el tracker sin desinstalar los hooks:

```bash
export RAGIT_DISABLED=1
```

> `ragit hook checkout|commit` son sub-comandos internos invocados por los propios hooks. No están pensados para uso manual.

---

## `ragit doctor`

Chequeo integral:

- Existencia y validez de `config.yaml`.
- Conectividad y scopes del token de GitLab.
- Conectividad de Jira (si está configurado).
- Instalación de los hooks en el repo actual.
- Estado del tracker: sesión activa y worklogs pendientes.
- Notificaciones configuradas.

```bash
ragit doctor
```

Devuelve un resumen `✓ / ⚠ / ✗` y sugiere el siguiente paso para cada aviso o error.

---

## `ragit --version`

Muestra la versión del binario.
