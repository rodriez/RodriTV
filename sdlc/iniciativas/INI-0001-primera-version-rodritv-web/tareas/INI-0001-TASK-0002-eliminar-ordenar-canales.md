# INI-0001-TASK-0002: Eliminar y ordenar canales

- **Iniciativa:** INI-0001
- **Tipo:** funcionalidad
- **Estado:** terminada
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0001-TASK-0002
- **Proyecto:** web
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** 11 % → 12 % = 1 % (aproximado: el 11 % se leyó al cerrar TASK-0001, no al tomar esta)
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
El Administrador elimina canales y cambia su orden en la lista.

## Criterios de aceptación
- [x] Eliminar pide confirmación y hace un borrado lógico (Replace con `DELETED`); el canal deja de verse (FEAT-0004).
- [x] Tras eliminar, las posiciones se reajustan sin hueco, con un Replace por canal que cambia, en orden ascendente (FEAT-0004).
- [x] Con botones subir y bajar se cambia el orden, sin posiciones repetidas (FEAT-0005).
- [x] Si un reemplazo falla a la mitad, se muestra el error y volver a ordenar deja las posiciones consecutivas y sin repetir.
- [x] Ningún dato del canal se pierde al reemplazarlo.
- [x] Las pantallas se usan bien en celular y en laptop, sin desplazamiento horizontal.

## Dependencias
- INI-0001-TASK-0000
