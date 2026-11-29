# Runbook: <qué prueba>

- **Prueba:** integración | e2e | otra
- **Proyecto:** <el que prueba, según `sdlc/config.md`; o el repositorio>
- **Usado por:** <ids de tareas>
- **Nombre del ambiente:** <prefijo>-<id de tarea>   (único por corrida)
- **Al terminar, el ambiente queda:** apagado | disponible

## Requisitos
- <herramienta y versión exacta>
- Variables: ver `assets/.env.example` (los valores reales nunca se guardan aquí)

## Assets disponibles
| Asset | Para qué | Cómo se usa |
|---|---|---|
| assets/<archivo> | <levanta el ambiente> | `<comando>` |

## Pasos
1. **<acción>**
   - Comando: `<comando exacto>`
   - Resultado esperado: <qué se debe ver>
2. ...

## Decisiones tomadas al armarlo
- <configuración o detalle que costó resolver y por qué es así>
