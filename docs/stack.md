# Stacked MRs

Una *stack* es una cadena de ramas donde cada una está basada en la anterior en lugar de en `develop`. Permite trocear un cambio grande en MRs pequeñas y revisables sin esperar a mergear la anterior.

`devflow` mantiene el árbol de ramas apiladas en `stack.json` (por repo).

## Crear una rama apilada

Estando en la rama padre (`feature/QMS-100-parte-1`):

```bash
devflow stack new feature/QMS-100-parte-2
```

- Ejecuta `git checkout -b feature/QMS-100-parte-2`.
- Registra `parte-2` como hija de `parte-1` en `stack.json`.
- Cuando hagas `devflow push`, si Jira está activo, la descripción de la MR incluirá un enlace a la MR padre.

## Ver el árbol

```bash
devflow stack list
```

Muestra el árbol con el estado *live* de cada MR consultado a GitLab (opened / merged / closed).

## Actualizar hijas tras mergear la padre

Después de que se mergee `feature/QMS-100-parte-1`:

```bash
devflow stack update feature/QMS-100-parte-1
```

Para cada hija:

1. Cambia el `target_branch` de su MR en GitLab al `defaults.target_branch` (`develop` por defecto).
2. Actualiza el `parent` en `stack.json`.
3. Hace `git checkout` a la hija y `git merge <target>` para reencadenarla.

Si hay conflictos en el merge se avisa y se continúa con la siguiente; resolverás cada una manualmente.

## Buenas prácticas

- Mantén las stacks cortas (2–3 niveles). Cuantas más ramas, más doloroso el rebase si la primera cambia.
- Menciona en la descripción de cada MR *qué* aporta esa capa concreta.
- Antes de `stack update`, asegúrate de tener el árbol de trabajo limpio (`git status`).
