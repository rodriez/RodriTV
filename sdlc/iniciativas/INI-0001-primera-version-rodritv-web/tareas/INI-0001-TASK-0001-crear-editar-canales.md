# INI-0001-TASK-0001: Crear y editar canales y sus señales

- **Iniciativa:** INI-0001
- **Tipo:** funcionalidad
- **Estado:** terminada
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0001-TASK-0001
- **Proyecto:** web
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** L
- **Presupuesto:** L 8 %
- **Consumo real:** 11 % → 11 % = 0 % (aproximado)
- **Iteraciones:** 1/3
- **Forzada por el colaborador:** no

## Qué y para qué
El Administrador da de alta y modifica canales con su logo y señales, sin usar la API a mano.

## Criterios de aceptación
- [x] Se crea un canal con nombre, logo opcional, posición y al menos una señal; nace `PAUSED` (FEAT-0001).
- [x] Se edita nombre, logo, posición, estado y señales, con las mismas validaciones que el alta (FEAT-0002).
- [x] Se pueden agregar y quitar señales, de 1 a 5, cada una con URL y prioridad (FEAT-0006).
- [x] Cada señal permite navegador, refresco (mínimo 5 s) y buffer (mayor que 0) (FEAT-0007).
- [x] La Web impide posiciones repetidas entre canales y prioridades repetidas dentro de un canal.
- [x] La pantalla avisa que las señales con `needBrowser` todavía no se reproducen.
- [x] Los errores de validación se muestran sin perder lo escrito.
- [x] Las pantallas se usan bien en celular y en laptop, sin desplazamiento horizontal.

## Dependencias
- INI-0001-TASK-0000
