# Iniciativa INI-0003: Video "Buscando señal"

- **Id:** INI-0003
- **Colaborador:** Rodrigo Frias
- **Petición:** `sdlc/peticiones/2026-12-01-video-buscando-senal.md`
- **Estado:** terminada
- **Presupuesto de planificación:** 4 % — **Consumo real:** sin dato (13 % semanal al cerrar; sin lectura al empezar)

## Valor
Hoy el televidente que consulta un canal apagado espera sin ver nada, o recibe un error. Funcionó si en el televisor se ve "Buscando señal" y después el canal, sin tocar el control.

## Reutiliza
La retransmisión actual: su lista de segmentos, la marca de discontinuidad y el failover.

## Hoja de ruta
| Id | Tarea | Proyecto | Tamaño | Depende de | En paralelo con |
|---|---|---|---|---|---|
| INI-0003-TASK-0000 | Mostrar "Buscando señal" mientras se enciende un canal | core | M | — | — |

## Decisiones
- El video de aviso es un archivo generado de antemano con `ffmpeg` (texto blanco sobre fondo negro, 720p, audio en silencio) que va dentro de Core. Core no codifica video.
- "Problemas Técnicos" queda fuera: si ninguna señal responde, se sigue viendo "Buscando señal" mientras Core reintenta. Esta v1 no cumple el último punto de FEAT-0016.

## Riesgos y contras
- SSIPTV podría no tolerar el cambio de video (se congela o se corta) → probarlo primero en el televisor; si falla, parar y revisar el enfoque.
- El televisor reproduce los segmentos de aviso ya pedidos, así que la señal puede tardar unos segundos más en verse → usar segmentos cortos.
- Con buffer, el aviso dura al menos lo que tarda en llenarse → aceptado.
- Si el canal está caído, el aviso queda sin fin y no se distingue de uno que está cargando → aceptado para la v1.

## Después de la v1
- "Problemas Técnicos" (FEAT-0013), también cuando fallan todas las señales al encender.
- Mostrar un video de aviso si la señal se corta durante la transmisión.
