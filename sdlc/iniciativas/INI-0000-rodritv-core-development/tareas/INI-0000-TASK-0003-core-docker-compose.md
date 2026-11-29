# INI-0000-TASK-0003: Core en docker-compose e instalación

- **Iniciativa:** INI-0000
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0000-TASK-0003
- **Proyecto:** compartido
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** 8 % semanal al empezar → sin dato al cerrar
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Instalar y levantar Core junto al resto (FEAT-0015).

## Criterios de aceptación
- [ ] `make install` levanta Core junto con la base de datos y la API; `make uninstall` lo elimina.
- [ ] Core se conecta a la API dentro de la red de docker-compose e inicia cuando esta responde.
- [ ] Otro equipo de la intranet puede cargar la lista `.m3u`.

## Dependencias
- INI-0000-TASK-0000

## Runbooks
- ninguno
