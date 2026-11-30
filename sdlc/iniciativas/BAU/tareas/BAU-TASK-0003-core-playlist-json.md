# BAU-TASK-0003: Core guarda la lista en playlist.json

- **Iniciativa:** BAU
- **Tipo:** ajuste
- **Estado:** en curso
- **Colaborador:** Rodrigo Frias
- **Asignada a:** agente Claude Sonnet 5.5
- **Rama:** BAU-TASK-0003
- **Proyecto:** core (incluye cambios de `compartido`, ver "Forzada")
- **Integrable sola:** sí
- **Riesgo:** medio
- **Tamaño:** M
- **Presupuesto:** M 4 %
- **Consumo real:** (inicial: pendiente del dato de /usage)
- **Iteraciones:** 0/3
- **Forzada por el colaborador:** sí. Toca `core` y `compartido` (`docker-compose.yaml`, `setup.sh`, `purge.sh`) en una sola tarea. Contra señalada: son dos proyectos, que se verifican por separado.

## Qué y para qué
Que Core conserve la última lista de canales, también al recrear su contenedor, y pueda publicarla aunque la API no responda (FEAT-0009).

## Criterios de aceptación
- [ ] Cada vez que Core carga los canales desde la API, guarda la lista en `$HOME/.cache/playlist.json`.
- [ ] `GET /channels.m3u` lee los canales de ese archivo.
- [ ] La retransmisión toma las señales del mismo archivo, para que todo canal listado se pueda reproducir.
- [ ] Si la API no responde, se publica la lista del archivo anterior y Core sigue con sus 5 intentos.
- [ ] Sin archivo, o con un archivo dañado, la lista responde 404.
- [ ] Una carga fallida no modifica el archivo, y nunca se lee a medio escribir.
- [ ] El archivo solo lo puede leer el usuario de Core, porque contiene las URL de las señales con sus claves.
- [ ] La imagen de Core crea `$HOME/.cache` con permiso de escritura.
- [ ] `docker-compose.yaml` monta `${RODRITV_HOME:-${HOME}/rodritv}/core/cache` en `/home/rodritv/.cache`.
- [ ] `make install` crea esa carpeta de modo que Core pueda escribir en ella.
- [ ] `make uninstall` la elimina y lo avisa antes de confirmar.
- [ ] La lista se conserva tras recrear los contenedores.
- [ ] FEAT-0009 en `docs/manual.md` y `CLAUDE.md` quedan actualizados.

## Notas
- Se mantiene el `depends_on` de Core sobre la API: `docker-compose up` no inicia Core si la API no está sana. La lista guardada sirve cuando Core se reinicia solo o si la API falla al cargar.
- Con la API caída, la lista puede mostrar canales ya pausados o borrados.

## Dependencias
- ninguna

## Runbooks
- ninguno
