# Configuración de mate-sdlc

Sin secretos: nunca guardes aquí claves, tokens ni contraseñas. Borra las secciones que no uses.

## Seguimiento
- **Proveedor:** archivos | jira | trello | <otro>
- **Dónde:** <proyecto, tablero o espacio del proveedor; por ejemplo, proyecto Jira `RTV`>
- **Acceso:** MCP <nombre del servidor> | CLI <comando> | manual
- **Formato de id:** <por ejemplo, `RTV-123`; lo asigna el proveedor>
- **Nombre de rama:** `<id>` <u otro formato, si el id no sirve como nombre de rama>
- **Iniciativa BAU:** <id en el proveedor, por ejemplo, `RTV-1`>

### Equivalencias
| mate-sdlc | Proveedor |
|---|---|
| Iniciativa | <Épica> |
| Tarea | <Task> |
| Dependencia | <enlace "is blocked by", o "en la descripción"> |

### Estados
| mate-sdlc | Tarea en el proveedor | Iniciativa en el proveedor |
|---|---|---|
| `pendiente` | <To Do> | — |
| `aprobada` | — | <To Do> |
| `en curso` | <In Progress> | <In Progress> |
| `en revisión` | <In Review> | — |
| `bloqueada` | <estado, o etiqueta `bloqueada`> | — |
| `cancelada` | <estado o resolución, por ejemplo `Won't Do`> | — |
| `terminada` | <Done> | <Done> |

## Comparación de ramas
<solo si el remoto no es GitHub o la rama principal no es `main`; por ejemplo, `https://gitlab.com/<grupo>/<repo>/-/compare/develop...<rama>`>

## Proyectos
Solo en monorepos. Sin esta sección, el repositorio es un solo proyecto.

| Proyecto | Carpetas | Verificar | Se despliega | Usado por |
|---|---|---|---|---|
| <api> | <cmd/api, build/api> | `<comandos de lint y tests de ese proyecto>` | sí | — |
| compartido | <internal/> | lo de cada proyecto que lo usa | no | <api, worker> |
