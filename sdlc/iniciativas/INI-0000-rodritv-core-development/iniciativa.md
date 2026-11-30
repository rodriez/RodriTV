# Iniciativa INI-0000: RodriTV Core Development

- **Id:** INI-0000
- **Colaborador:** Rodrigo Frias
- **Petición:** `sdlc/peticiones/2026-11-29-rodritv-core.md`
- **Estado:** terminada
- **Presupuesto de planificación:** 4 % — **Consumo real:** sin dato

## Valor
Ver en SSIPTV los canales ya cargados, sin cortes cuando vence la autenticación o falla una señal. Funcionó si un canal real se ve de forma continua en el televisor.

## Reutiliza
La API de canales y la prueba de concepto de retransmisión. La prueba está en `docs/_poc`, un enlace a una carpeta fuera del repositorio, excluido de git: solo está disponible en la máquina del colaborador.

## Hoja de ruta
| Id | Tarea | Proyecto | Tamaño | Depende de | En paralelo con |
|---|---|---|---|---|---|
| INI-0000-TASK-0000 | Ejecutable Core y lista `.m3u` | core | M | — | — |
| INI-0000-TASK-0001 | `.m3u8` por canal: retransmisión, refresco y buffer | core | L | 0000 | 0003 |
| INI-0000-TASK-0002 | Failover entre señales | core | M | 0001 | 0003 |
| INI-0000-TASK-0003 | Core en docker-compose e instalación | compartido | S | 0000 | 0001, 0002 |

## Decisiones
- Solo se retransmiten señales que ya son `m3u8`, con o sin refresco.
- Las señales con `needBrowser` se saltan.
- Refresco: la dirección autenticada se reutiliza y la URL original se vuelve a pedir cada `refreshRateSeconds`, no en cada consulta (la prueba de concepto la pide cada 2 s).

## Riesgos y contras
- Los segmentos se guardan en memoria y crece con cada canal encendido → medirla en TASK-0001.
- La prueba no contempla `EXT-X-KEY`, `EXT-X-MAP` ni audio en pista separada → se soporta lo que ya funciona con las fuentes del colaborador.
- El refresco difiere del comportamiento probado → verificarlo contra una fuente real.
- Un `refreshRateSeconds` mayor que la duración real de la autenticación produce cortes → configurarlo con margen.
- Sin videos de aviso, si fallan todas las señales el televisor se queda cargando o muestra un error → aceptado para la v1.
- Sin regenerar la lista, cada cambio en los canales requiere reiniciar Core → aceptado para la v1.

## Después de la v1
- Navegador headless u otra extracción desde la web (`needBrowser`).
- Videos "Buscando señal" y "Problemas Técnicos" (FEAT-0016, FEAT-0013).
- Regenerar la lista (FEAT-0017).
- Estado en vivo y probar señal (FEAT-0014, FEAT-0008).
- Conservar la última lista entre reinicios (parte de FEAT-0009).
