# RodriTV — Manual de features

Describe cómo debe funcionar el producto. La información general y el glosario están en [main.md](main.md).

Cada feature tiene un identificador estable (`FEAT-XXXX`) para referenciarla desde PRD, RFC y SPECS. Un identificador no se reutiliza ni se renumera.

## Índice

| ID | Feature | Área |
|---|---|---|
| [FEAT-0001](#feat-0001--crear-canal) | Crear canal | Canales |
| [FEAT-0002](#feat-0002--consultar-y-editar-canales) | Consultar y editar canales | Canales |
| [FEAT-0003](#feat-0003--estados-del-canal) | Estados del canal | Canales |
| [FEAT-0004](#feat-0004--eliminar-canales) | Eliminar canales | Canales |
| [FEAT-0005](#feat-0005--ordenar-la-lista) | Ordenar la lista | Canales |
| [FEAT-0006](#feat-0006--señales-de-un-canal) | Señales de un canal | Señales |
| [FEAT-0007](#feat-0007--opciones-de-una-señal) | Opciones de una señal | Señales |
| [FEAT-0008](#feat-0008--probar-una-señal) | Probar una señal | Señales |
| [FEAT-0009](#feat-0009--lista-unificada-m3u) | Lista unificada `.m3u` | Reproducción |
| [FEAT-0010](#feat-0010--reproducción-por-canal-m3u8) | Reproducción por canal `.m3u8` | Reproducción |
| [FEAT-0011](#feat-0011--retransmisión-compartida) | Retransmisión compartida | Reproducción |
| [FEAT-0012](#feat-0012--cambio-automático-de-señal) | Cambio automático de señal | Reproducción |
| [FEAT-0013](#feat-0013--problemas-técnicos) | Problemas Técnicos | Reproducción |
| [FEAT-0016](#feat-0016--buscando-señal) | Buscando señal | Reproducción |
| [FEAT-0017](#feat-0017--regenerar-la-lista) | Regenerar la lista | Operación |
| [FEAT-0014](#feat-0014--estado-en-vivo) | Estado en vivo | Operación |
| [FEAT-0015](#feat-0015--despliegue) | Despliegue | Operación |

## Gestión de canales

### FEAT-0001 — Crear canal

El administrador da de alta un canal desde la Web, a través de la API.

- El nombre es obligatorio.
- El logo es opcional: el administrador puede cargar la URL de una imagen que identifica al canal. La API no valida esa URL.
- La posición debe ser 0 o mayor y no puede repetirse entre canales. Lo controla la Web; la API no rechaza posiciones repetidas.
- Debe tener al menos una señal (ver [FEAT-0006](#feat-0006--señales-de-un-canal)).
- El sistema asigna el id.
- Todo canal nace en estado `PAUSED`.

### FEAT-0002 — Consultar y editar canales

El administrador ve los canales en la Web y puede modificar su nombre, logo, posición, estado y señales.

- Se muestran los canales `ACTIVE` y `PAUSED`.
- Una edición debe cumplir las mismas reglas de validación que el alta.
- Editar un canal no interrumpe a quien lo está mirando: Core sigue usando la señal en curso. Los cambios llegan a Core al reiniciarlo o regenerar la lista; un canal encendido toma las señales nuevas recién cuando se apaga o Core se reinicia.

### FEAT-0003 — Estados del canal

El administrador puede activar y pausar un canal. El estado define dónde se ve y si se puede reproducir.

| Estado | Visible en la Web | En la lista `.m3u` | Su `.m3u8` responde |
|---|---|---|---|
| `ACTIVE` | Sí | Sí | Sí |
| `PAUSED` | Sí | No | No |
| `DELETED` | No | No | No |

- Un canal que no figura en la lista tampoco responde en su endpoint `.m3u8`.
- La retransmisión de un canal `PAUSED` nunca se inicia.
- Si se pausa o elimina un canal que alguien está mirando, Core pasa a transmitirle el video de "Problemas Técnicos" cuando se entera del cambio.
- La Web refleja el cambio de estado al momento; la lista `.m3u` y los endpoints `.m3u8`, al reiniciar Core o [regenerar la lista](#feat-0017--regenerar-la-lista).

### FEAT-0004 — Eliminar canales

Existen dos borrados:

| Borrado | Operación de la API | Efecto |
|---|---|---|
| Lógico | Reemplazo (Replace) del canal con estado `DELETED` | El canal se conserva en la base de datos con estado `DELETED`. |
| Físico | Borrado (Delete) del canal | El canal se elimina definitivamente de la base de datos. |

- Al eliminar un canal en la Web, esta hace un borrado lógico: usa Replace para cambiar su estado a `DELETED`.
- Un canal `DELETED` no se puede recuperar.
- Al borrar un canal, las posiciones de los demás se reajustan para que queden consecutivas, sin hueco. Por ejemplo, si se borra el canal en la posición 2, el de la 3 pasa a la 2, el de la 4 a la 3, y así sucesivamente.
- El reajuste lo hace la Web: primero marca el canal como `DELETED` y luego llama a la operación de reemplazo (Replace) de la API por cada canal que cambia de posición, en orden ascendente.
- Cada vez que la API inicia, borra definitivamente los canales en estado `DELETED`.
- La API ofrece además un borrado físico inmediato, para limpiar canales viejos.

### FEAT-0005 — Ordenar la lista

El administrador cambia desde la Web la posición de los canales. Ese orden es el que se ve en la lista `.m3u`. Dos canales no pueden tener la misma posición. Esta regla la controla la Web; la API no rechaza posiciones repetidas.

## Señales

### FEAT-0006 — Señales de un canal

- Un canal tiene entre 1 y 5 señales.
- Cada señal requiere una URL.
- Cada señal requiere una prioridad de 1 o mayor, que no puede repetirse dentro del canal. Lo controla la Web; la API no rechaza prioridades repetidas.
- Las señales se ordenan por prioridad: la de valor más bajo es siempre la primera.

### FEAT-0007 — Opciones de una señal

Las opciones son independientes y pueden combinarse en una misma señal.

| Opción | Cuándo se usa | Comportamiento | Regla |
|---|---|---|---|
| Navegador (`needBrowser`) | La URL es una página web que contiene el video. | Core la abre en un navegador sin interfaz (headless), extrae la URL del video y la retransmite. | — |
| Refresco (`needRefresh`, `refreshRateSeconds`) | La autenticación de la señal vence cada cierto tiempo. | Core renueva la señal con la frecuencia indicada. | Mínimo 5 segundos. |
| Buffer (`bufferEnabled`, `bufferSize`) | La señal es inestable. | Core acumula video antes de entregarlo. | Tamaño en segundos, mayor que 0. |

### FEAT-0008 — Probar una señal

Desde la Web, el administrador puede comprobar si una señal responde.

## Reproducción

### FEAT-0009 — Lista unificada `.m3u`

Core publica una única lista que SSIPTV carga para mostrar los canales.

- Core lee los canales desde la API al iniciar y trabaja con esa lista local.
- En la versión 1, los cambios hechos después (alta, edición, activación, pausa, eliminación u orden) se aplican en Core al reiniciarlo o al [regenerar la lista](#feat-0017--regenerar-la-lista).
- Core conserva la última versión generada de la lista, también entre reinicios y al recrear su contenedor. La lista y la reproducción de los canales usan esa misma versión.
- Una lectura fallida de los canales no modifica la versión guardada. Mientras Core no pueda leerlos, esa versión puede incluir canales que ya se pausaron o eliminaron.
- Si la API no está lista cuando Core inicia, Core usa esa última versión.
- Si la API no está lista y no existe una versión anterior, o esta está dañada, el endpoint de la lista general `.m3u` responde 404.
- Al iniciar, Core intenta leer los canales hasta 5 veces, con 5 minutos entre intentos. Si todos fallan, no vuelve a intentar: sigue así hasta que se reinicie o se regenere la lista.
- Incluye solo los canales `ACTIVE`.
- Los canales se ordenan por posición.
- Cada entrada apunta al endpoint `.m3u8` del canal.
- Cada entrada incluye la información del canal, con su logo. Si el canal no tiene logo, la entrada se publica sin él.

### FEAT-0010 — Reproducción por canal `.m3u8`

Cada canal se reproduce desde un endpoint `.m3u8` identificado por su id. El televidente recibe siempre la transmisión desde Core, no desde la fuente original.

- Solo responden los canales `ACTIVE`. La excepción es quien ya estaba mirando un canal que se pausa o elimina (ver [FEAT-0003](#feat-0003--estados-del-canal)).

### FEAT-0011 — Retransmisión compartida

- Core abre una sola conexión a la fuente por canal y la reparte entre todos los televisores que lo miran.
- Todos los canales comienzan apagados: la retransmisión se inicia cuando un televidente consulta el canal.
- La retransmisión de un canal se detiene tras 1 hora sin ningún televidente.

### FEAT-0012 — Cambio automático de señal

Cuando una señal se interrumpe, Core cambia a otra para que el televidente no perciba el corte.

- La señal inicial es la de prioridad más baja en valor.
- Al fallar, se pasa a la siguiente según el orden de prioridad.
- La señal que responde se mantiene hasta que se corte o se apague Core. No se vuelve a una anterior solo porque se haya recuperado.

### FEAT-0013 — Problemas Técnicos

Si ninguna señal del canal está disponible, ya sea al encenderlo o durante la transmisión, Core transmite en bucle un video corto con el texto **"Problemas Técnicos"**, hasta que alguna señal vuelva.

- Cuando fallan todas las señales, Core espera 30 segundos y reintenta desde el principio, en orden de prioridad.
- Este ciclo se repite hasta que alguna señal responda.
- El mismo video se muestra a quien está mirando un canal que se pausa o elimina. En ese caso no se reintentan las señales.

### FEAT-0016 — Buscando señal

Al consultar un canal apagado, el televidente ve de inmediato un video con el texto **"Buscando señal"** mientras Core inicia la retransmisión.

- Aplica la primera vez que se consulta el canal y cuando se vuelve a él después de que la retransmisión se detuvo.
- Cuando la señal está lista, Core cambia del video a la señal sin que el televidente perciba una interrupción.
- Las señales se prueban en orden de prioridad.
- Si ninguna logra transmitir, se pasa a [Problemas Técnicos](#feat-0013--problemas-técnicos).

## Operación

### FEAT-0017 — Regenerar la lista

El administrador puede pedir desde la Web que Core regenere su lista de canales, sin reiniciarlo.

- Core expone un endpoint que dispara la regeneración: `POST /channels/reload`.
- Si la API no está disponible, Core no hace nada: conserva su lista actual y no devuelve error. Lo mismo si no puede guardar la lista nueva.
- La respuesta indica si la lista se actualizó: `{"updated": true}` o `{"updated": false}`.
- Al regenerar, Core vuelve a leer los canales desde la API y aplica los cambios.
- Las cargas de la lista van de a una: si hay otra en curso, la regeneración espera a que termine.
- La regeneración no toca los canales encendidos: siguen con las señales que tenían hasta apagarse (ver [FEAT-0011](#feat-0011--retransmisión-compartida)). Un canal que se pausó o eliminó deja de responder en su `.m3u8`.
- Core rechaza el pedido si un navegador lo envía desde otro origen.
- En la Web, el botón "Regenerar la lista" muestra "Lista actualizada", "No se pudo actualizar; se conserva la anterior" o, si Core no responde, un aviso de que no se pudo hablar con él.
- SSIPTV puede conservar la lista anterior: puede hacer falta recargarla en el televisor.

### FEAT-0014 — Estado en vivo

La Web muestra qué canales se están transmitiendo y con qué señal.

### FEAT-0015 — Despliegue

Todos los componentes se instalan y levantan juntos con docker-compose, cada uno en su contenedor. Los canales almacenados y la última lista generada por Core se conservan entre reinicios.
