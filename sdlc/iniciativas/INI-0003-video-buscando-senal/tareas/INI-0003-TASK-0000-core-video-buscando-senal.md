# INI-0003-TASK-0000: Mostrar "Buscando señal" mientras se enciende un canal

- **Iniciativa:** INI-0003
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0003-TASK-0000
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** alto
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** semanal 13 % → 13 % = menos de 1 % (aproximado)
- **Iteraciones:** 1/3
- **Forzada por el colaborador:** no

## Qué y para qué
Que el televidente vea de inmediato un video de aviso al consultar un canal apagado, y pase solo a la señal cuando está lista (FEAT-0016). Lo primero es probar en el televisor que SSIPTV tolera el cambio de video.

## Criterios de aceptación
- [x] Al consultar un canal apagado, su `.m3u8` responde de inmediato con el video "Buscando señal", en bucle.
- [x] Cuando la señal está lista (con buffer, cuando se llenó), la retransmisión pasa a la señal sin que el televidente haga nada.
- [x] Una vez que empezó la señal, no se vuelve al video de aviso.
- [x] Las señales se prueban en orden de prioridad; si ninguna responde, se sigue viendo "Buscando señal" mientras Core reintenta.
- [x] Al volver a un canal que se apagó por falta de televidentes, el aviso se muestra de nuevo.
- [x] Los canales que no se pueden reproducir siguen respondiendo 404.
- [x] El video está generado con `ffmpeg` y va dentro de Core, que no necesita `ffmpeg` para funcionar.
- [x] El cambio del aviso a la señal se ve bien en SSIPTV, con al menos un canal real. Verificado por el colaborador.

## Dependencias
- ninguna

## Runbooks
- ninguno
