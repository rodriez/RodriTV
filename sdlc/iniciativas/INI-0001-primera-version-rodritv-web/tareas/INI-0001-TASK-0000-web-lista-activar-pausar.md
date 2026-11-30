# INI-0001-TASK-0000: Ejecutable Web: lista de canales, activar y pausar

- **Iniciativa:** INI-0001
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0001-TASK-0000
- **Proyecto:** web
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** sin dato
- **Iteraciones:** 1/3
- **Forzada por el colaborador:** no

## Qué y para qué
Nuevo contenedor en Go que sirve la SPA (HTMX y JavaScript vanilla) y hace de BFF con la API, para ver los canales y activarlos o pausarlos.

## Criterios de aceptación
- [x] `cmd/web` escucha en el puerto 9292, toma la dirección de la API de `API_URL`, tiene `GET /healthz` y su `build/web/Dockerfile`.
- [x] La lista muestra los canales `ACTIVE` y `PAUSED` ordenados por posición, con nombre, logo (si tiene), posición y estado (FEAT-0002).
- [x] Se puede activar y pausar un canal; la pantalla refleja el cambio al momento y no se pierde ningún otro dato del canal (FEAT-0003).
- [x] Si la API falla, se muestra un error comprensible.
- [x] HTMX se sirve desde el propio contenedor.
- [x] Se rechazan las peticiones que modifican datos desde otro origen.
- [x] Las URL de las señales no se escriben en los logs.
- [x] Las pantallas se usan bien en celular y en laptop, sin desplazamiento horizontal.
- [x] `docs/main.md` describe RodriTV Web como servidor (BFF) más SPA, incluido el diagrama y el glosario (BFF).
- [x] `sdlc/config.md` tiene el proyecto `web` con sus carpetas y comandos, y lo incluye en "Usado por" de `compartido`.

## Dependencias
- ninguna
