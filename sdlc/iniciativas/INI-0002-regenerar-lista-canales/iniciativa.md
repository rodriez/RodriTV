# Iniciativa INI-0002: Regenerar la lista de canales

- **Id:** INI-0002
- **Colaborador:** Rodrigo Frias
- **Petición:** `sdlc/peticiones/2026-11-30-regenerar-lista.md`
- **Estado:** terminada
- **Presupuesto de planificación:** 4 % — **Consumo real:** sin dato

## Valor
El Administrador aplica los cambios de los canales sin reiniciar Core. Funcionó si un canal nuevo aparece en el televisor tras apretar el botón y recargar la lista en SSIPTV.

## Reutiliza
La carga de la lista que Core ya hace al iniciar y el BFF de RodriTV Web.

## Hoja de ruta
| Id | Tarea | Proyecto | Tamaño | Depende de | En paralelo con |
|---|---|---|---|---|---|
| INI-0002-TASK-0000 | Endpoint en Core para regenerar la lista | core | S | — | 0001 |
| INI-0002-TASK-0001 | Dirección de Core para la Web en docker-compose | compartido | S | — | 0000 |
| INI-0002-TASK-0002 | Botón "Regenerar la lista" en la Web | web | S | 0000, 0001 | — |

## Decisiones
- La regeneración solo recarga la lista; las Retransmisiones encendidas no se tocan.
- Core responde sin error aunque no pueda actualizar (FEAT-0017), pero indica si la lista se actualizó.

## Riesgos y contras
- Un canal encendido sigue con las señales anteriores hasta apagarse (1 hora sin televidentes) → aceptado; para forzarlo se reinicia Core.
- Al pausar o eliminar un canal que se está mirando, su `.m3u8` deja de responder tras regenerar → aceptado: se regenera en horarios de bajo tráfico.
- Sin autenticación, cualquier equipo de la red puede regenerar → aceptado: solo vuelve a leer la API.
- SSIPTV puede conservar la lista anterior → puede hacer falta recargarla en el televisor.

## Después de la v1
- Apagar las Retransmisiones de los canales cuyas señales cambiaron.
- Estado en vivo (FEAT-0014).
