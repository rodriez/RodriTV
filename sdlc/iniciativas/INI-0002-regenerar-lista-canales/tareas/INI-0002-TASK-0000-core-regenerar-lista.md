# INI-0002-TASK-0000: Endpoint en Core para regenerar la lista

- **Iniciativa:** INI-0002
- **Tipo:** funcionalidad
- **Estado:** en curso
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0002-TASK-0000
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** sin dato al empezar
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Que Core vuelva a leer los canales sin reiniciarse, para aplicar los cambios del Administrador (FEAT-0017).

## Criterios de aceptación
- [ ] `POST /channels/reload` vuelve a leer los canales desde la API y reemplaza la lista (FEAT-0017).
- [ ] Si la API no está disponible o la lista no se puede guardar, conserva la anterior y responde sin error, indicando que no se actualizó.
- [ ] Una regeneración no corre a la vez que otra carga de la lista, incluida la del arranque (`go test -race`).
- [ ] Las Retransmisiones encendidas no se tocan.
- [ ] Rechaza las peticiones de otro origen hechas desde un navegador.
- [ ] `docs/manual.md` (FEAT-0017) describe la respuesta y qué pasa con los canales encendidos.

## Dependencias
- ninguna

## Runbooks
- ninguno
