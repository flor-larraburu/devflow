# Troubleshooting

Antes de nada, ejecuta:

```bash
devflow doctor
```

El comando cubre el 90 % de los problemas: config faltante, token inválido, hooks no instalados, worklogs atascados, etc.

---

## Instalación

### `command not found: devflow`

El binario está en `$(go env GOPATH)/bin` pero esa ruta no está en el `PATH`.

- **macOS/Linux** — añade a `~/.zshrc` / `~/.bashrc`:
  ```bash
  export PATH="$(go env GOPATH)/bin:$PATH"
  ```
- **Windows** — añade `%USERPROFILE%\go\bin` al `Path` del usuario (ver [installation.md](./installation.md#windows)).

Verifica: `which devflow` (macOS/Linux) o `Get-Command devflow` (PowerShell).

### `make install` falla con `go: command not found`

Instala Go 1.26+ (`brew install go` o `winget install --id GoLang.Go`) y reabre la shell.

### En Windows los hooks no se ejecutan

Los hooks son `sh`. Necesitas **Git para Windows** (que incluye `sh.exe`). Instálalo desde <https://git-scm.com/download/win>.

---

## Configuración

### `no se encontró la configuración en ...`

Crea el archivo en la ruta que te indica el mensaje. Contenido mínimo en [configuration.md](./configuration.md).

### `falta gitlab.host` / `falta gitlab.token`

El YAML no está parseando bien o esos campos están vacíos. Comprueba indentación (dos espacios, no tabs) y que no falten comillas si tu token tiene caracteres raros.

---

## GitLab

### `GitLab API: 401 Unauthorized`

- Token caducado o revocado → crea uno nuevo con scope **`api`**.
- Host mal escrito (¿con `/api/v4`?). Debe ser sólo `https://gitlab.example.com`.

### `GitLab token: faltan scopes: api`

Regenera el token en *User Settings → Access Tokens* marcando **api**. Los scopes `read_api`, `read_repository` no bastan.

### `ya existe una MR abierta para <src> → <dst>`

Es informativo: la URL de la MR ya existente se incluye en el error. Haz `devflow mr ready` o continúa trabajando en esa MR.

### `no se puede mergear automáticamente: hay conflictos`

Ocurre con `devflow push --merge`. Ejecuta un `devflow get -t <target>`, resuelve conflictos, `git push` y vuelve a intentarlo (o mergea manualmente en GitLab).

### `no se pudo determinar la rama actual (HEAD detached?)`

Estás en un commit sin rama. Haz `git checkout -b <nueva-rama>` primero.

---

## Jira

### `jira no está configurado en config.yaml`

Añade el bloque `jira:` con `url`, `user` y `token`. Ver [configuration.md](./configuration.md#jira-opcional).

### `Jira API: 401 / 403`

- El **user** debe ser tu email en Jira.
- El **token** es un *API token* de <https://id.atlassian.com/manage-profile/security/api-tokens>, **no** tu password.

### La rama no se detecta como tarea Jira

Comprueba que el nombre casa con `defaults.branch_pattern`. El default espera `feature/`, `fix/` o `chore/` + `KEY-123-...`. Ajusta el regex si tu equipo usa otro convenio; la key **debe estar en el segundo grupo capturado**.

### `no se pudo transicionar QMS-123 a "En revisión"`

Los nombres en `jira.statuses.*` deben coincidir **exactamente** con las transiciones disponibles desde el estado actual (mayúsculas, tildes, espacios). Consulta con tu admin de Jira o mira el workflow del proyecto.

---

## Tracker

### `devflow status` no muestra la sesión que esperaba

- ¿Está `DEVFLOW_DISABLED` puesto? Compruébalo con `echo $DEVFLOW_DISABLED` (o `$env:DEVFLOW_DISABLED`).
- ¿Están instalados los hooks? `devflow doctor` lo dirá.
- ¿El nombre de la rama casa con `branch_pattern`?

### Los worklogs no llegan a Jira

Se acumulan en `pending.json`:

```bash
devflow pending           # ver
devflow pending --retry   # reintentar
devflow sync              # equivalente
```

Si siguen fallando, mira el motivo concreto en la salida (permiso denegado sobre la issue, transición inválida, etc.).

### Duplicados de imputación

Nunca deberían pasar: cada worklog se elimina de `pending.json` sólo si Jira responde 2xx. Si crees ver un duplicado, verifica el histórico en la propia tarea de Jira: `devflow` **añade** worklogs, nunca los edita.

### Reiniciar el estado del tracker

Última opción. Cierra `devflow stop` primero. Después:

- macOS: `rm ~/Library/Application\ Support/devflow/data/state.json`
- Windows: `Remove-Item $env:APPDATA\devflow\data\state.json`

`pending.json` conviene **no borrarlo** — perderías imputaciones.

---

## Hooks

### `hook/post-checkout: existe sin devflow`

Ya había un hook propio en el repo. Ejecuta:

```bash
devflow hooks install
```

`devflow` concatena su bloque preservando el tuyo.

### El checkout es más lento

El hook llama a `devflow`, que abre `config.yaml` y toca `state.json`. Debería ser instantáneo; si notas segundos, revisa el tamaño de `pending.json` o si el disco está saturado.

---

## Notificaciones

### `stale.notify_channel no está configurado`

Añade `notify_channel:` bajo `stale:`. Formatos válidos en [notifications.md](./notifications.md).

### Slack devuelve 403 / invalid_payload

- Revisa que la URL siga activa (los webhooks pueden revocarse).
- No añadas `Authorization`: el webhook usa la URL como credencial.

### Teams no recibe nada

Los conectores de Teams están en deprecación en algunos tenants. Alternativa: usa un Power Automate flow que acepte webhook y publique en Teams, y apunta `notify_channel` a esa URL.

---

## ¿Aún no funciona?

1. `devflow doctor`
2. Comprueba versión: `devflow --version`
3. Recompila con la rama principal: `git pull && make install`
4. Abre un issue con:
   - Output completo de `devflow doctor`
   - Comando exacto que falla
   - SO y versión de Go (`go version`)
