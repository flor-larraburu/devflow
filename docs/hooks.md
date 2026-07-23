# Git hooks y tracker de tiempo

`devflow` instala dos hooks en cada repo donde ejecutas `devflow hooks install`:

- **`post-checkout`** — arranca/para el timer cuando cambias de rama.
- **`post-commit`** — guarda un checkpoint parcial en cada commit.

Ambos son scripts `sh` cortos que llaman al binario `devflow hook ...`. Están diseñados para **no bloquear nunca** una operación de git: cualquier fallo se traga silenciosamente.

## Instalación

```bash
cd /ruta/al/repo
devflow hooks install
```

Si el repo ya tenía hooks `post-checkout` o `post-commit`, `devflow` **concatena** su script preservando el contenido previo. Un marcador `# devflow-hooks-managed` evita duplicados.

Para verificar que están instalados:

```bash
devflow doctor
```

## Desactivar temporalmente

Sin desinstalar los hooks, exporta la variable:

```bash
export DEVFLOW_DISABLED=1
```

Todos los hooks salen inmediatamente con éxito. Útil, por ejemplo, durante un rebase largo o cuando cambias de rama para experimentar.

## Cómo funciona el tracker

1. Haces `git checkout feature/QMS-123-algo`.
2. El `post-checkout` invoca `devflow hook checkout` que:
   - Cierra la sesión anterior (si la había): calcula el tiempo desde el `Start` menos huecos superiores a `tracker.idle_threshold_minutes`, y si supera `tracker.min_track_minutes` lo imputa a Jira.
   - Extrae la key de Jira de la nueva rama con `defaults.branch_pattern`.
   - Si detecta key, arranca una sesión nueva y transita la tarea a `jira.statuses.in_progress`.
3. Cada `git commit` dispara `post-commit`, que guarda un checkpoint parcial (`SavePartial`). Así, si te olvidas de hacer `stop`, no pierdes el tiempo trabajado.

Estado observable con:

```bash
devflow status
devflow log
```

## Si Jira falla

- El worklog se guarda en `pending.json`.
- `devflow pending` lo lista, `devflow pending --retry` o `devflow sync` lo reintentan.
- Cada `post-commit` intenta también reprocesar pendientes.

## Desinstalar los hooks

Edita `.git/hooks/post-checkout` y `.git/hooks/post-commit` en tu repo y borra las líneas entre el shebang y el marcador `# devflow-hooks-managed` (o borra los archivos completos si `devflow` los creó desde cero).

## Windows

Los hooks son scripts `sh`. Funcionan si:

- Estás usando **Git para Windows** (incluye `sh.exe`).
- Estás usando **Git Bash** o **WSL**.

Desde una PowerShell "pura" sin Git Bash, git ejecuta los hooks igualmente vía `sh.exe` embebido.

## Rutas relevantes

- Script hook: `<repo>/.git/hooks/{post-checkout,post-commit}`.
- Estado del tracker: ver [configuration.md](./configuration.md#directorio-de-datos).
