# Referencia de comandos

Convención de este documento: los comandos se ejecutan **dentro de un repo git** salvo indicación contraria.

Ayuda embebida:

```bash
devflow --help
devflow <comando> --help
```

---

## `devflow push`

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
devflow push

# push contra main
devflow push -t main

# crear rama y MR en un solo paso
devflow push -b feature/QMS-123-nuevo-boton

# push, esperar mergeabilidad y mergear
devflow push --merge

# descripción larga desde archivo
devflow push -F ./MR.md
```

---

## `devflow publish`

Alias amigable para `git push --set-upstream <remote> <rama-actual>`.

### Flags

| Flag | Alias | Default | Descripción |
|------|-------|---------|-------------|
| `--remote` | `-r` | `origin` | Remote al que publicar. |

```bash
devflow publish
devflow publish -r upstream
```

---

## `devflow get`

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
devflow get -t develop
```

---

## `devflow mr ready`

Quita el prefijo `Draft:` de la MR abierta de la rama actual y transita la tarea Jira a `statuses.in_review` (si Jira está configurado y la key es detectable).

```bash
devflow mr ready
```

---

## `devflow mrs`

Lista todas las MRs abiertas del proyecto detectado por el remote de la config.

Muestra: iid, título, estado, reviewer principal e inactividad (desde la última nota/actividad).

```bash
devflow mrs
```

---

## `devflow stale`

Lista las MRs sin actividad más allá de `stale.hours`.

### Flags

| Flag | Default | Descripción |
|------|---------|-------------|
| `--notify` | `false` | Envía la lista al canal `stale.notify_channel`. |

```bash
devflow stale
devflow stale --notify
```

Ver [notifications.md](./notifications.md) para configurar el canal.

---

## `devflow stack`

Gestión de ramas apiladas. Ver [stack.md](./stack.md) para la guía completa.

| Sub-comando | Descripción |
|-------------|-------------|
| `devflow stack new <rama>`    | Crea `<rama>` desde la actual, hace checkout y la registra apilada. |
| `devflow stack list`          | Muestra el árbol de ramas apiladas del repo actual. |
| `devflow stack update <rama>` | Tras mergear `<rama>`, cambia el target de sus hijas al target por defecto y las mergea. |

---

## Tracker de tiempo

Estos comandos requieren Jira configurado para imputar; sin él, todo se acumula en `pending.json`.

### `devflow status`

Muestra el tiempo acumulado **hoy** por tarea y la sesión activa.

```bash
devflow status
```

### `devflow log`

Resumen de horas por tarea de la **semana actual** con total.

```bash
devflow log
```

### `devflow stop`

Pausa el timer e imputa lo acumulado a Jira. Si la sesión dura menos de 1 minuto, no se imputa.

```bash
devflow stop
```

### `devflow restart`

Reanuda el timer pausado.

```bash
devflow restart
```

### `devflow pending`

Lista los worklogs guardados que aún no se han imputado a Jira.

| Flag | Default | Descripción |
|------|---------|-------------|
| `--retry` | `false` | Intenta imputar todos los pendientes ahora. |

```bash
devflow pending
devflow pending --retry
```

### `devflow sync`

Alias operativo para reintentar la imputación de pendientes. Se recomienda si has estado sin red.

```bash
devflow sync
```

---

## Git hooks

Ver [hooks.md](./hooks.md) para el detalle.

### `devflow hooks install`

Instala los hooks `post-checkout` y `post-commit` en el repo actual (o en el que indiques con `--repo`). Si ya existían hooks propios, `devflow` los concatena preservando el contenido previo.

| Flag | Default | Descripción |
|------|---------|-------------|
| `--repo` | (repo actual) | Ruta al repo destino. |

```bash
devflow hooks install
devflow hooks install --repo ~/dev/otro-repo
```

Para desactivar temporalmente el tracker sin desinstalar los hooks:

```bash
export DEVFLOW_DISABLED=1
```

> `devflow hook checkout|commit` son sub-comandos internos invocados por los propios hooks. No están pensados para uso manual.

---

## `devflow doctor`

Chequeo integral:

- Existencia y validez de `config.yaml`.
- Conectividad y scopes del token de GitLab.
- Conectividad de Jira (si está configurado).
- Instalación de los hooks en el repo actual.
- Estado del tracker: sesión activa y worklogs pendientes.
- Notificaciones configuradas.

```bash
devflow doctor
```

Devuelve un resumen `✓ / ⚠ / ✗` y sugiere el siguiente paso para cada aviso o error.

---

## `devflow --version`

Muestra la versión del binario.
