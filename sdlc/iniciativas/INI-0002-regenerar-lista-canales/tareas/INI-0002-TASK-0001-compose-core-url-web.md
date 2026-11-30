# INI-0002-TASK-0001: Dirección de Core para la Web en docker-compose

- **Iniciativa:** INI-0002
- **Tipo:** funcionalidad
- **Estado:** terminada
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0002-TASK-0001
- **Proyecto:** compartido
- **Integrable sola:** sí
- **Riesgo:** bajo
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** 12 % semanal al empezar (aproximado) → 12 % al cerrar = 0 % (aproximado)
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Que la Web instalada sepa dónde está Core, para poder pedirle la regeneración.

## Criterios de aceptación
- [x] El contenedor de la Web recibe `CORE_URL` apuntando a Core en la red de docker-compose (FEAT-0015).
- [x] La Web actual sigue funcionando igual con la variable presente.

## Dependencias
- ninguna

## Runbooks
- ninguno
