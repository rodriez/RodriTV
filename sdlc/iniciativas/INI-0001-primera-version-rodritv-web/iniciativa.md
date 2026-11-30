# Iniciativa INI-0001: Primera versión de RodriTV Web

- **Id:** INI-0001
- **Colaborador:** Rodrigo Frias
- **Petición:** `sdlc/peticiones/2026-11-29-rodritv-web.md`
- **Estado:** terminada
- **Presupuesto de planificación:** 4 % — **Consumo real:** sin dato

## Valor
El Administrador gestiona los canales desde el celular o la laptop, sin llamar a la API a mano. Funcionó si un canal dado de alta desde la Web se ve en el televisor tras reiniciar Core.

## Reutiliza
RodriTV API sin cambios (incluido el logo, BAU-TASK-0001), `internal/health` y la instalación con docker-compose.

## Hoja de ruta
| Id | Tarea | Proyecto | Tamaño | Depende de | En paralelo con |
|---|---|---|---|---|---|
| INI-0001-TASK-0000 | Ejecutable Web: lista de canales, activar y pausar | web | M | — | — |
| INI-0001-TASK-0001 | Crear y editar canales y sus señales | web | L | 0000 | 0002, 0003 |
| INI-0001-TASK-0002 | Eliminar y ordenar canales | web | M | 0000 | 0001, 0003 |
| INI-0001-TASK-0003 | Web en docker-compose e instalación | compartido | S | 0000 | 0001, 0002 |

## Decisiones
- RodriTV Web es un contenedor en Go que sirve la SPA y hace de BFF: llama a la API y devuelve HTML a HTMX. El navegador solo habla con la Web.
- HTMX se sirve desde el propio contenedor, no desde internet.
- La Web queda abierta a la intranet (`WEB_BIND` = `0.0.0.0`, puerto 9292). La API sigue accesible solo desde la máquina donde corre.
- Todas las pantallas se usan bien en celular y en laptop.
- Se ordena con botones subir y bajar, no arrastrando.
- La API no cambia.

## Riesgos y contras
- Sin autenticación, cualquier dispositivo de la red puede borrar canales y ver las URL de las señales, con sus credenciales → aceptado: se confía en la intranet (`docs/main.md`).
- Otra página abierta en el navegador podría enviar órdenes a la Web → el BFF rechaza las peticiones de otro origen.
- Reajustar posiciones es un reemplazo por canal; si falla a la mitad quedan huecos o repetidas → la Web muestra el error y volver a ordenar lo corrige.
- `needBrowser` se puede marcar pero Core salta esas señales → la pantalla lo avisa.
- Cada cambio requiere reiniciar Core para verse en el televisor → aceptado para la v1.
- Con botones subir y bajar, mover un canal muchas posiciones son muchos toques → también se puede cambiar la posición al editarlo.
- TASK-0001 y TASK-0002 tocan las mismas pantallas → posibles conflictos si van en paralelo.

## Después de la v1
- Regenerar la lista (FEAT-0017).
- Estado en vivo (FEAT-0014).
- Probar una señal (FEAT-0008).
- Borrado definitivo de los canales `DELETED` al iniciar la API (FEAT-0004, proyecto api).
- Borrado físico desde la Web.
- Autenticación.
