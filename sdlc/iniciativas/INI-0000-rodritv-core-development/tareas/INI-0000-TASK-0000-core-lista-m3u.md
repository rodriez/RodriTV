# INI-0000-TASK-0000: Ejecutable Core y lista `.m3u`

- **Iniciativa:** INI-0000
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0000-TASK-0000
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** 8 % al empezar → sin dato al cerrar
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Crear RodriTV Core y publicar la lista que carga SSIPTV (FEAT-0009).

## Criterios de aceptación
- [ ] Existen `cmd/core` y `build/core/Dockerfile`; la dirección de la API es configurable.
- [ ] Core lee los canales desde la API al iniciar, sin acceder a la base de datos.
- [ ] La lista `.m3u` incluye solo los canales `ACTIVE`, ordenados por posición.
- [ ] Cada entrada lleva la información del canal y su logo (sin logo, se publica sin él) y apunta a su endpoint `.m3u8`.
- [ ] Si la API no estaba disponible al iniciar, la lista responde 404 y Core no reintenta.

## Dependencias
- ninguna

## Runbooks
- ninguno
