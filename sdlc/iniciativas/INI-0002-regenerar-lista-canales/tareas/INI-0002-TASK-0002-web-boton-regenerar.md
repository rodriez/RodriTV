# INI-0002-TASK-0002: Botón "Regenerar la lista" en la Web

- **Iniciativa:** INI-0002
- **Tipo:** funcionalidad
- **Estado:** terminada
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0002-TASK-0002
- **Proyecto:** web
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** 12 % semanal al empezar (aproximado) → 12 % al cerrar = 0 % (aproximado)
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Que el Administrador pida la regeneración desde RodriTV Web (FEAT-0017).

## Criterios de aceptación
- [x] Un botón "Regenerar la lista" pide a Core la regeneración a través del BFF, con la dirección de `CORE_URL`.
- [x] Muestra "Lista actualizada" o "No se pudo actualizar; se conserva la anterior".
- [x] Si Core no responde, lo avisa.
- [ ] El botón se usa bien en celular y en laptop.
- [x] `CLAUDE.md` indica `CORE_URL` en la forma de correr la Web.

## Dependencias
- INI-0002-TASK-0000
- INI-0002-TASK-0001

## Runbooks
- ninguno
