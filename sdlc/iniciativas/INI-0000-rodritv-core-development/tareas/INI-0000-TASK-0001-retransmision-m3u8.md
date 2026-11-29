# INI-0000-TASK-0001: Retransmisión por `.m3u8` con refresco y buffer

- **Iniciativa:** INI-0000
- **Tipo:** funcionalidad
- **Estado:** en revisión
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** INI-0000-TASK-0001
- **Proyecto:** core
- **Integrable sola:** sí
- **Riesgo:** alto
- **Tamaño:** L
- **Presupuesto:** L 8 %
- **Consumo real:** 8 % al empezar → sin dato al cerrar
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** no

## Qué y para qué
Reproducir cada canal desde Core (FEAT-0007, FEAT-0010, FEAT-0011), llevando la prueba de concepto de `docs/_poc` a varios canales. Usa la primera señal por prioridad sin `needBrowser`.

## Criterios de aceptación
- [ ] El endpoint `.m3u8` responde solo para canales `ACTIVE`; para el resto, 404.
- [ ] El televidente recibe el video desde Core, no desde la fuente.
- [ ] Hay una sola retransmisión por canal, compartida entre televisores.
- [ ] La retransmisión se inicia al consultar el canal y se detiene tras 1 hora sin televidentes.
- [ ] Con `needRefresh`, la dirección autenticada se reutiliza y la URL original se vuelve a pedir cada `refreshRateSeconds`; la anterior sigue en uso hasta que la nueva entregue video.
- [ ] Si la dirección autenticada falla antes, se vuelve a la URL original sin esperar.
- [ ] Sin `needRefresh`, la dirección obtenida se reutiliza mientras responda.
- [ ] Con `bufferEnabled`, se acumulan `bufferSize` segundos antes de entregar.
- [ ] Una fuente real con refresco se ve en forma continua en el televisor durante al menos 5 minutos, sin repetir ni saltar segmentos.
- [ ] La entrega informa la memoria usada por canal encendido.

## Dependencias
- INI-0000-TASK-0000

## Runbooks
- ninguno
