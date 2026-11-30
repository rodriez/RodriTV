# RodriTV — Información general

## Qué es

RodriTV es un agregador de canales de TV. Reúne señales de distintas fuentes y las entrega como una única lista IPTV (`.m3u`).

Cada canal puede tener varias señales de transmisión. Si una se corta, RodriTV cambia a otra sin que el televidente perciba una interrupción.

## Contexto de uso

- Se instala localmente, en una intranet privada con salida a internet.
- Está pensado para uso doméstico, con pocos televisores.
- Los televisores usan **SSIPTV**, una aplicación de terceros. Ya fue probada en pruebas de concepto y soporta los formatos de video de las fuentes.

## Actores

| Actor | Qué hace | Con qué |
|---|---|---|
| Administrador | Gestiona canales y señales | RodriTV Web |
| Televidente | Mira los canales | SSIPTV |

## Componentes

| Componente | Tecnología | Responsabilidad |
|---|---|---|
| Base de datos | PostgreSQL | Almacena los canales y sus señales. |
| RodriTV API | Go | Administra los canales. |
| RodriTV Web | Servidor en Go (BFF) y SPA con HTMX y JavaScript vanilla | Interfaz del administrador para gestionar canales y señales. El servidor entrega la SPA e intermedia entre ella y RodriTV API. |
| RodriTV Core | Servidor | Publica los endpoints `.m3u` y `.m3u8` y gestiona la retransmisión: conexión a las fuentes, buffer y cambio de señal. |

Cada componente corre en su propio contenedor y el conjunto se despliega con docker-compose.

```mermaid
flowchart LR
    admin([Administrador]) --> spa[SPA en el navegador]
    spa -->|HTML| web[RodriTV Web: BFF]
    web -->|JSON| api[RodriTV API]
    web -->|regenerar lista| core
    api --> db[(PostgreSQL)]
    core -->|lee canales al iniciar| api
    tv([TV con SSIPTV]) -->|".m3u / .m3u8"| core[RodriTV Core]
    core -->|señales| fuentes([Fuentes en internet])
```

RodriTV Core lee la lista de canales desde RodriTV API al iniciar y cuando el administrador pide regenerarla desde la Web; no accede directamente a la base de datos.

La SPA y el BFF forman RodriTV Web: el navegador solo habla con el BFF, que consulta la API y le responde HTML.

El diagrama muestra los flujos principales. Cómo conoce la Web el estado de las transmisiones se definirá en los RFC.

## Glosario

| Término | Definición |
|---|---|
| Canal | Entrada de la lista que ve el televidente. Tiene nombre, logo, posición, estado y señales. |
| Señal | Fuente de transmisión de un canal. Un canal tiene hasta 5. |
| Estado | Situación del canal: `ACTIVE`, `PAUSED` o `DELETED`. |
| Prioridad | Número que ordena las señales de un canal. La de valor más bajo es la primera. |
| Posición | Número que ordena los canales en la lista. |
| Lista `.m3u` | Lista unificada con todos los canales disponibles. |
| Endpoint `.m3u8` | Dirección propia de cada canal, identificada por su id, desde la que se reproduce. |
| Failover | Cambio automático a otra señal cuando la actual se corta. |
| BFF | Servidor de RodriTV Web que entrega la SPA e intermedia entre ella y RodriTV API. |
| Buffer | Video acumulado antes de entregarlo, para absorber cortes o variaciones de la fuente. |

## Supuestos y fuera de alcance

- No hay autenticación en la Web, la API ni los endpoints de reproducción: se confía en la intranet privada.
- RodriTV no está diseñado para exponerse a internet.
- La aplicación del televisor es de terceros y no forma parte del producto.

## Versiones futuras

**Versión 2 — Actualización por eventos.** Se integrará RabbitMQ: la API publicará eventos de cambio y Core se suscribirá a ellos para actualizar su lista local automáticamente. La versión 1 no maneja eventos.

## Documentos

- [Manual de features](manual.md)
