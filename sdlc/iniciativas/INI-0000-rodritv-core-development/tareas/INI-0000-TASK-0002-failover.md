# INI-0000-TASK-0002: Failover entre señales

- **Iniciativa:** INI-0000
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0000-TASK-0002
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** al empezar sin dato (la lectura anterior fue 9 % semanal) → 9 % al cerrar = menos de 1 % (aproximado); sesión al 25 %
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Cambiar de señal cuando la actual se corta (FEAT-0012).

## Criterios de aceptación
- [ ] La señal inicial es la de menor valor de prioridad; las señales con `needBrowser` se saltan.
- [ ] Al fallar una señal se pasa a la siguiente por prioridad, sin que el televidente tenga que hacer nada.
- [ ] La señal que responde se mantiene; no se vuelve a una anterior solo porque se recuperó.
- [ ] Si fallan todas, Core espera 30 segundos y reintenta desde la primera, hasta que alguna responda.

## Dependencias
- INI-0000-TASK-0001

## Runbooks
- ninguno
