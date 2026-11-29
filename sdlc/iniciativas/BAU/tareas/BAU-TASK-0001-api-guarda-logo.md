# BAU-TASK-0001: La API no guarda el logo del canal

- **Iniciativa:** BAU
- **Tipo:** bug
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** BAU-TASK-0001
- **Proyecto:** api
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** sin dato
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Al crear o reemplazar un canal, el logo enviado se pierde: `TvChannelRequest.ToChannel()` no copia `Logo`. Sin él, la lista `.m3u` sale sin logos (FEAT-0001, FEAT-0002, FEAT-0009).

## Criterios de aceptación
- [x] Al crear un canal con logo, el logo se guarda y se devuelve.
- [x] Al reemplazar un canal, se guarda el logo enviado; si se omite, se borra (como describe `api/openapi.yml`).
- [x] Un test falla sin la corrección y pasa con ella.
- [x] Los tests del proyecto `api` pasan (agregado con aprobación: dos tests ya fallaban por no insertar `logo`).

## Dependencias
- ninguna
