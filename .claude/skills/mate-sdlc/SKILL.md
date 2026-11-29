---
name: mate-sdlc
description: Metodología SDLC Lean para trabajar con IA. Usar cuando el colaborador quiera planificar una Iniciativa, presentar una Petición de funcionalidad, tomar o implementar una tarea, corregir un bug, hacer un hotfix o un ajuste, correr un runbook de pruebas, o configurar un proveedor externo de tareas (Jira, Trello, etc.). Carga siempre el lenguaje ubicuo del proyecto y deriva a la sub-skill de la fase que corresponda.
---

# SDLC (router)

Esta skill no resuelve nada por sí misma: carga el contexto del proyecto y deriva a **una sola** sub-skill. Nunca cargues más de una sub-skill a la vez.

**Rutas:** `fases/` y `plantillas/` son relativas a la carpeta de esta skill; `sdlc/` es relativa a la raíz del repositorio.

## 1. Siempre, antes de cualquier cosa

1. Lee `sdlc/config.md` si existe: dice qué **seguimiento** se usa (sección 3) y qué **proyectos** tiene el repositorio (sección 4). Si no existe, el seguimiento es por archivos y el repositorio es un solo proyecto.
2. Lee `sdlc/glosario.md`. Habla **solo** con esos términos (lenguaje ubicuo). Nunca inventes un término ni uses uno nuevo sin aprobación.
3. Si no existe `sdlc/glosario.md`, o falta la Iniciativa BAU en el seguimiento, propone el **arranque** (sección 7).
4. No leas nada más todavía. Cada sub-skill pide lo que necesita.

**Cómo se edita el glosario:** una línea por término, en orden alfabético, para que dos colaboradores en paralelo casi nunca choquen. Solo se agregan términos con aprobación. En un monorepo, si un término vale solo para un proyecto, dilo en su definición.

## 2. Derivar según lo que pide el colaborador

| El colaborador quiere… | Cargar |
|---|---|
| Planificar, confeccionar una Iniciativa o presentar una Petición de funcionalidad | `fases/fase-1-iniciativa.md` |
| Tomar, implementar o continuar una tarea | `fases/fase-2-tarea.md` |
| Corregir un bug, hacer un hotfix o un ajuste | `fases/fase-2-tarea.md` (tarea BAU, sin fase 1) |
| Correr un runbook o una prueba costosa | `fases/runbook.md` |
| Usar un proveedor externo de tareas | Sección 3 de este archivo, "Configurar un proveedor" |
| No queda claro | Haz **una** pregunta corta: "¿Quieres planificar algo nuevo, trabajar en una tarea o correr un runbook?" |

Si en medio del trabajo cambia la intención (por ejemplo, durante una tarea aparece algo nuevo para planificar), termina o pausa lo actual con aprobación del colaborador y deriva de nuevo.

### Iniciativa BAU (vía rápida)
- `BAU` es una Iniciativa especial para bugs, hotfixes y ajustes. Se crea vacía en el arranque y **nunca se cierra**.
- Sus tareas **se saltan la fase 1**: no llevan Petición, listas de control ni hoja de ruta. Van directo a la fase 2, con sus mismos puntos de control ✋ (plan y entrega).
- Cualquier colaborador puede crear tareas BAU, al momento de empezar a trabajarlas.
- Una funcionalidad nueva no es BAU: va por la fase 1.

## 3. Seguimiento: archivos o proveedor externo

**Seguimiento** = dónde viven las Iniciativas y las tareas, con su estado. Por defecto son archivos en `sdlc/`. También puede ser un proveedor externo (Jira, Trello, etc.). Cuando las fases dicen "en el seguimiento", con archivos significa editar el archivo; con un proveedor, hacerlo en el proveedor.

- **Una sola fuente de verdad.** Con un proveedor, las Iniciativas y las tareas viven solo allí: no crees sus archivos en `sdlc/` ni uses `indice.md`. En `sdlc/` quedan `config.md`, el glosario, las Peticiones y los runbooks.
- **Identificadores.** Con archivos, los de la sección 6. Con un proveedor, los que asigna el proveedor (por ejemplo, `RTV-123` en Jira). En las fases, `<id>` es el id de la tarea en el seguimiento.
- **Equivalencias.** Cada concepto de mate-sdlc se corresponde con uno del proveedor, según `config.md`. Conocidas: **Jira**: Iniciativa → Épica, tarea → Task, BAU → una épica `BAU` permanente. Para cualquier otro proveedor, pide al colaborador las equivalencias; no las supongas.
- **Estados.** Cada estado se corresponde con uno del proveedor. Si el proveedor no tiene alguno (por ejemplo, `bloqueada`), `config.md` dice cómo marcarlo (una etiqueta o un campo).
- **Campos.** Lo que el proveedor no tenga (Tipo, Presupuesto, Consumo real, Iteraciones, Motivo…) va en la descripción, con el formato de la plantilla. Si la tarea la ejecuta un agente, se asigna al colaborador y la descripción dice "Ejecuta: agente <modelo>".
- **Acceso, en este orden:**
  1. Su **MCP**, si está entre tus herramientas.
  2. Su **CLI**, si `config.md` la indica y está instalada.
  3. **Manual:** le dices al colaborador exactamente qué crear o cambiar, y él te pasa el contenido o el id resultante.

  Si un acceso falla o no tiene permisos, dilo y pasa al siguiente. Nunca des por hecho un cambio que el proveedor no confirmó.
- Lo que se crea o cambia en el proveedor lo ve todo el equipo: hazlo solo en los pasos que lo indican, que ya tienen su aprobación.

### Configurar un proveedor
1. Con `plantillas/config.md`, arma la sección "Seguimiento" de `sdlc/config.md`: proveedor, dónde (proyecto o tablero), acceso, equivalencias, estados y el id de la Iniciativa BAU (créala en el proveedor si no existe).
   - **Proveedor conocido:** propón sus equivalencias; el colaborador solo confirma o corrige. Los estados propónlos a partir de los que tenga el proyecto en el proveedor.
   - **Proveedor desconocido:** pide al colaborador cada equivalencia y cada estado.
2. ✋ **Aprobación**, y se publica como una tarea BAU de tipo ajuste: la configuración aprobada es su plan.
3. Si ya hay Iniciativas abiertas en archivos, no las migres por tu cuenta: propón al colaborador qué hacer con ellas.

Nunca guardes credenciales en `config.md`: el acceso se configura fuera del repositorio.

## 4. Proyectos (monorepos)

**Proyecto** = una parte del repositorio que se verifica y se despliega (o se publica) por separado: un servicio, una app, una librería. Sin la sección "Proyectos" en `config.md`, el repositorio es un solo proyecto.

- **Una tarea, un proyecto.** Si un cambio necesita varios, se divide en tareas con dependencias: primero la del proyecto que ofrece el cambio, compatible hacia atrás, y después una por cada proyecto que lo usa. Si no puede ser compatible hacia atrás, va en una sola tarea solo si el colaborador la fuerza, anotando el motivo.
- **Integrable sola.** Al llegar a la rama principal, la tarea no rompe nada aunque las siguientes no estén. Si su proyecto se despliega, también se puede desplegar sola. Las tareas de solo documentación, tests o configuración cumplen la regla con ser integrables: pertenecen al proyecto que documentan o prueban, o a `compartido`.
- **Código compartido.** Las carpetas que usan varios proyectos forman el proyecto `compartido`. Un cambio ahí se verifica con los comandos de cada proyecto que las usa.
- **Verificar barato.** Corre solo los comandos del proyecto de la tarea (los de `config.md`, o los de las convenciones si no hay), no los del repositorio entero.
- **Convenciones.** Las de la raíz y las de la carpeta del proyecto.

## 5. Reglas que valen en todas las fases

- **Regla de oro:** gastar la menor cantidad de tokens posible. Nunca a costa de seguridad, criterios de aceptación ni aprobación humana.
- Lee solo lo necesario. Prefiere un comando o herramienta antes que razonar.
- Usa el modelo más pequeño que alcance y Effort en Low (si no puedes fijarlo tú, recuérdale al colaborador que lo configure).
- **Puntos de control ✋:** Iniciativa, plan de tarea, entrega de tarea. Por excepción: desvío o exceso de presupuesto.
- **Pregunta fija ante un desvío:** *"¿Esto cambia los criterios de aceptación o el alcance?"*
- **Un colaborador, una tarea a la vez.**
- Máximo 3 iteraciones (rechazos) por tarea; después se cambia el enfoque.
- Habla breve, concreto y con ejemplos. Propón y explica; nunca apliques sin aprobación.
- Nunca guardes secretos (claves, tokens, contraseñas) en `sdlc/`.
- **Colaborador** = la persona que manda a implementar una tarea o a planificar una Iniciativa. **Asignada a** = quien ejecuta la tarea, sea humano o agente.
- **Convenciones del proyecto** = `CLAUDE.md` y `AGENTS.md` (los que existan, en la raíz y en la carpeta del proyecto) y las skills de `.claude/skills/`.
- **Verificación:** corre los linters, tests y escáneres que el proyecto tenga definidos. Si falta alguno, dilo en la entrega; no lo instales ni lo inventes.

### Estados
| Estado de la tarea | Quién lo pone |
|---|---|
| `pendiente` | El agente, al crearla |
| `en curso` | El agente, al tomarla o al retomarla tras un rechazo o un bloqueo |
| `bloqueada` | El agente, cuando algo externo impide avanzar o el colaborador lo pide; siempre avisa y anota el motivo |
| `cancelada` | El agente, solo cuando el colaborador decide que no se hará; anota el motivo |
| `en revisión` | El agente, al entregarla; siempre avisa al colaborador |
| `terminada` | El colaborador |

Cada vez que el agente pasa una tarea a `en revisión`, avisa al colaborador que está lista para revisar. El agente nunca pone `terminada` por iniciativa propia: la pasa cuando el colaborador la aprueba.

- Una tarea `bloqueada` no cuenta para "una tarea a la vez": el colaborador puede tomar otra. Se retoma cuando se resuelve el motivo.
- `cancelada` es definitivo: no se retoma y su id no se reutiliza. El agente puede proponer cancelar, nunca decidirlo.
- Si otra tarea depende de una `bloqueada` o `cancelada`, avisa al colaborador.

| Estado de la Iniciativa | Cuándo |
|---|---|
| `aprobada` | El colaborador aprueba la hoja de ruta (antes no se crea nada) |
| `en curso` | Se toma su primera tarea |
| `terminada` | Todas sus tareas están `terminada` o `cancelada` (una `bloqueada` la mantiene abierta) |

La Iniciativa `BAU` es la excepción: siempre está `en curso`, tenga o no tareas pendientes. El agente actualiza el estado de la Iniciativa en el seguimiento (con archivos, en `iniciativa.md` y en `sdlc/indice.md`).

### Consumo
Los presupuestos son un porcentaje del límite semanal del Plan Pro.
- **Si no puedes dar un presupuesto acertado, la tarea queda `sin presupuesto`.** No pongas un número por completar el campo; di en una línea por qué. El tamaño (S, M, L) se indica igual y el consumo real se anota igual.
- Una tarea `sin presupuesto` no tiene control por exceso de presupuesto; el resto de los puntos de control se mantiene.
- Al empezar y al cerrar, pide al colaborador el porcentaje semanal usado que muestra `/usage`. El consumo real es la diferencia.
- Si la status line del proyecto guarda `rate_limits.seven_day.used_percentage`, léelo de ahí en vez de pedirlo.
- Es el uso de toda la cuenta del colaborador: si hubo otras sesiones en paralelo, o el límite se reinició en el medio, anótalo como aproximado o `sin dato`. Nunca lo estimes.

### Publicar una rama
Lo usan la planificación, la entrega y la cancelación. En este orden:
1. **Commit** en la rama, solo con los cambios de ese trabajo. El mensaje empieza con el id.
2. **Push:** `git push -u origin <rama>`.
3. **Abrir la comparación** contra `main` en el navegador: `https://github.com/<dueño>/<repo>/compare/main...<rama>` (`<dueño>/<repo>` sale de `git remote get-url origin`). En macOS, `open <url>`; en Linux, `xdg-open <url>`. Si el remoto no es GitHub, o la rama principal no es `main`, pide al colaborador el formato de la URL y guárdalo en `config.md`.
4. **Avisa al colaborador** con el enlace de la comparación.

Si el commit, el push o la apertura del navegador fallan, dilo con el error; no des por publicado lo que no se publicó. **El PR y el merge los hace el colaborador.** El agente nunca crea el PR, nunca hace merge y nunca hace push a `main`.

## 6. Estructura de `sdlc/` y trabajo en paralelo

**Un archivo por cosa**, identificadores que no chocan y estado dentro de cada archivo, para que varios colaboradores trabajen sin pisarse. Con un proveedor, solo existen `config.md`, `glosario.md`, `peticiones/` y `runbooks/`.

```text
sdlc/
├── config.md                    # seguimiento y proyectos (opcional)
├── glosario.md                  # lenguaje ubicuo (se carga siempre)
├── indice.md                    # una línea por Iniciativa: id, estado, resumen
├── peticiones/
│   └── <fecha>-<slug>.md        # una Petición por archivo
├── iniciativas/
│   ├── BAU/                     # bugs, hotfixes y ajustes; nunca se cierra
│   │   ├── iniciativa.md
│   │   └── tareas/
│   │       └── BAU-TASK-XXXX-<slug>.md
│   └── INI-XXXX-<slug>/
│       ├── iniciativa.md        # hoja de ruta, Después de la v1, Clarificaciones
│       └── tareas/
│           └── INI-XXXX-TASK-XXXX-<slug>.md   # una tarea por archivo, con estado y asignación
└── runbooks/
    └── <slug>/
        ├── runbook.md           # pasos exactos
        └── assets/              # scripts, configs, compose, datos de prueba
```

Las skills de desarrollo propias del proyecto van en `.claude/skills/<slug>/SKILL.md`.

Reglas de paralelismo:

- **Identificadores (con archivos):** Iniciativas `INI-XXXX`, sus tareas `INI-XXXX-TASK-XXXX` y las de BAU `BAU-TASK-XXXX`, con números correlativos de cuatro dígitos desde `0000` dentro de cada Iniciativa. Las Peticiones se nombran `<fecha>-<slug>`.
- **Numerar (con archivos):** `git fetch origin` y toma el número siguiente al mayor que exista, mirando la rama principal y los nombres de las ramas de `origin`. Publica la rama enseguida: si el push se rechaza porque ya existe, otro tomó ese número; toma el siguiente.
- **Cualquier colaborador puede planificar una Iniciativa.** Solo quien la planificó crea sus tareas, también las que surgen durante la implementación: quien implementa las propone. Las tareas BAU las crea cualquier colaborador.
- **Tomada = publicada.** Con archivos, una tarea está tomada cuando su rama existe en `origin`; por eso se publica al tomarla. Con un proveedor, cuando allí está asignada y `en curso`. Si ya está tomada por otro, no la tomes.
- **Ramas:** una por tarea, con el id como nombre (si el id del proveedor no sirve como nombre de rama, el formato que diga `config.md`), creada desde `main` actualizada.
- **Dependencias:** no se toma una tarea cuyas dependencias no estén `terminada` y en `main`: la rama nueva parte de ahí y no las tendría.
- Con archivos, las tareas de una Iniciativa se pueden tomar cuando su planificación ya está en `main`.
- `indice.md` tiene una línea por Iniciativa y solo cambia cuando cambia su estado, para minimizar conflictos.
- Los ambientes de un runbook usan un nombre único por tarea, para que dos corridas en paralelo no se pisen.

## 7. Arranque

Cuando falta `sdlc/glosario.md` o la Iniciativa BAU. Haz solo los pasos que falten:
1. **Glosario.**
   - **Proyecto con código:** extrae candidatos de lo más barato primero y para cuando tengas suficientes: README, `CLAUDE.md`, `AGENTS.md`, nombres de entidades o modelos del dominio y textos que ve el usuario final. No leas todo el código.
   - **Proyecto nuevo (greenfield):** créalo vacío con `plantillas/glosario.md`; crecerá con cada Iniciativa.
   - Presenta una lista corta (término, definición en una línea, dónde lo viste).
2. **Proyectos.** Si el repositorio tiene varias partes que se despliegan por separado (por ejemplo, varias carpetas en `cmd/`, `apps/`, `services/` o `packages/`, o varios Dockerfile), propón la tabla "Proyectos" de `plantillas/config.md`. Mira solo la estructura de carpetas y los archivos de build.
3. **Seguimiento.** Pregunta si usan un proveedor externo. Si sí, configúralo (sección 3); si no, archivos.
4. **Iniciativa BAU**, vacía: con archivos, `sdlc/iniciativas/BAU/iniciativa.md` con `plantillas/bau.md` y su línea en `sdlc/indice.md`; con un proveedor, la que indique `config.md`.
5. ✋ El colaborador aprueba, corrige o descarta cada cosa. Se publica como la primera tarea BAU, de tipo ajuste.

## 8. Plantillas

En `plantillas/`. Cárgalas solo cuando vayas a crear ese archivo:
`config.md`, `glosario.md`, `peticion.md`, `iniciativa.md`, `bau.md`, `tarea.md`, `runbook.md`, `encargo-subagente.md`, `skill-proyecto.md`.
