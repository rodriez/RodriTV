# Glosario del proyecto

Lenguaje ubicuo. Los agentes hablan solo con estos términos.
Una línea por término, en orden alfabético. Solo se agregan términos aprobados por un colaborador.

| Término | Significa | No confundir con | Origen |
|---|---|---|---|
| Administrador | Quien gestiona canales y señales desde RodriTV Web | Televidente | docs/main.md |
| BFF | Servidor de RodriTV Web que entrega la SPA e intermedia entre ella y RodriTV API | RodriTV API | INI-0001 |
| Buffer | Video acumulado antes de entregarlo, para absorber cortes o variaciones de la fuente | — | docs/main.md |
| Canal | Entrada de la lista que ve el televidente: nombre, logo, posición, estado y señales | Señal | docs/main.md |
| Endpoint `.m3u8` | Dirección propia de cada canal, identificada por su id, desde la que se reproduce | Lista `.m3u` | docs/main.md |
| Estado | Situación del canal: `ACTIVE`, `PAUSED` o `DELETED` | — | docs/main.md |
| Extractor | Componente de Core que obtiene los segmentos de una señal según su tipo | Señal | INI-0000 |
| Failover | Cambio automático a otra señal cuando la actual se corta | Refresco | docs/main.md |
| Lista `.m3u` | Lista unificada con todos los canales disponibles | Endpoint `.m3u8` | docs/main.md |
| Posición | Número que ordena los canales en la lista | Prioridad | docs/main.md |
| Prioridad | Número que ordena las señales de un canal; la de valor más bajo es la primera | Posición | docs/main.md |
| Refresco | Volver a pedir la URL original de una señal para obtener una dirección autenticada vigente | Failover | INI-0000 |
| Regeneración de lista | Core vuelve a leer los canales desde la API y reemplaza su lista, sin reiniciarse | Refresco | INI-0002 |
| Retransmisión | Entrega de un canal encendido, compartida entre televisores | Señal | INI-0000 |
| Segmento | Fragmento corto de video que compone una transmisión | — | INI-0000 |
| Sesión de origen | Uso de una dirección obtenida de la fuente, desde que se pide hasta que se reemplaza | — | INI-0000 |
| Señal | Fuente de transmisión de un canal; un canal tiene hasta 5 | Canal | docs/main.md |
| Televidente | Quien mira los canales con SSIPTV | Administrador | docs/main.md |
| Video de aviso | Video propio que Core transmite en lugar de la señal, como "Buscando señal" | Señal | INI-0003 |
