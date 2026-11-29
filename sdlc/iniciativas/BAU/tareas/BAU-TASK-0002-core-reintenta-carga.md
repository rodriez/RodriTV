# BAU-TASK-0002: Core reintenta la carga de canales

- **Iniciativa:** BAU
- **Tipo:** ajuste
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** BAU-TASK-0002
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** S
- **Presupuesto:** S 2 %
- **Consumo real:** 9 % semanal al empezar → sin dato al cerrar
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Que Core consiga la lista aunque la API no esté lista cuando arranca, por ejemplo al reiniciar la máquina, donde `depends_on` no se aplica. Complementa a INI-0000-TASK-0003.

## Criterios de aceptación
- [ ] Core intenta cargar los canales hasta 5 veces en total, con 5 minutos entre intentos.
- [ ] Los intentos no demoran el arranque: mientras no haya lista, `/channels.m3u` responde 404.
- [ ] Al cargar con éxito deja de intentar; no es una regeneración de la lista (FEAT-0017).
- [ ] Si fallan los 5 intentos, Core queda sin lista hasta reiniciarlo.
- [ ] La carga en segundo plano es segura frente a consultas simultáneas (`go test -race`).
- [ ] `docs/manual.md` (FEAT-0009) describe los reintentos en lugar de "Core no reintenta".

Reemplaza el criterio "Core no reintenta" de INI-0000-TASK-0000.

## Dependencias
- ninguna

## Runbooks
- ninguno
