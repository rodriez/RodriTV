# INI-0001-TASK-0003: Web en docker-compose e instalación

- **Iniciativa:** INI-0001
- **Tipo:** funcionalidad
- **Estado:** pendiente
- **Colaborador:** Rodrigo Frias
- **Asignada a:** nadie
- **Rama:** INI-0001-TASK-0003
- **Proyecto:** compartido
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:**
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
La Web se instala y levanta junto al resto de RodriTV.

## Criterios de aceptación
- [ ] `docker-compose.yaml` tiene el servicio `web`, que usa la API por la red interna y espera a que esté sana (FEAT-0015).
- [ ] Se publica en `WEB_BIND` (por defecto `0.0.0.0`) y `WEB_PORT` (por defecto 9292); la API no cambia su acceso.
- [ ] `make install` levanta la Web y `make uninstall` la quita.
- [ ] Desde un celular de la red se abre la Web y se ve la lista.

## Dependencias
- INI-0001-TASK-0000
