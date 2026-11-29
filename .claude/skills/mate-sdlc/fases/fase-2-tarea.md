# Fase 2: Ciclo de la Tarea

## Modo
**Resolutivo.** Tu trabajo es entregar la tarea cumpliendo sus criterios de aceptación, con calidad y sin gastar de más. Coordinas; el trabajo pesado lo delegas en sub-agentes con modelos pequeños.

`<id>` es el id de la tarea en el seguimiento, y también el nombre de su rama.

## Pasos
1. **Tomar la tarea.**
   - **Tarea BAU nueva (bug, hotfix o ajuste):** todavía no existe. Pide en una o dos preguntas qué pasa y qué se espera, y créala en la Iniciativa BAU del seguimiento con `plantillas/tarea.md`. Con archivos, numérala (sección 6 del router) y crea su archivo ya en la rama del paso 2; con un proveedor, usa el id que asigne. Sus criterios de aceptación se aprueban junto con el plan.

   1. **Leer la tarea.** Lee solo esa tarea en el seguimiento. No la tomes si está asignada a otro, si está `cancelada` o si alguna dependencia no está `terminada` y en `main`. Si está `bloqueada`, retómala solo si el motivo ya se resolvió. Con archivos, si su rama ya existe en `origin`, está tomada: si es tu tarea y la estás continuando, cámbiate a esa rama; si no, avisa al colaborador.
   2. **Crear la rama** `<id>` desde `main` actualizada: `git fetch origin` y `git switch --no-track -c <id> origin/main`. Si hay cambios sin commitear, detente y pregunta qué hacer con ellos. No los descartes ni los lleves a la rama por tu cuenta.
   3. **Asignarla.** En el seguimiento, escribe en `Colaborador` quién la manda a implementar y en `Asignada a` quién la ejecuta (humano, o agente con su modelo), pasa `Estado` a `en curso` y anota el consumo inicial. Si es la primera tarea de la Iniciativa, pasa la Iniciativa a `en curso`.
   4. **Publicar que la tomaste.** Con archivos, commit y push de la rama ya, sin comparación. Si el push se rechaza porque la rama existe, otro la tomó: avisa (en BAU, toma el número siguiente). Con un proveedor, el paso 3 ya lo publicó.
2. **Validar que sea una sola cosa.** ¿Toca un solo proyecto? ¿Es integrable sola (sección 4 del router)? Si falla algo, detente y propone dividirla; las tareas nuevas las crea quien planificó la Iniciativa.
3. **Contexto mínimo.** Lee las convenciones de la raíz y de la carpeta del proyecto, y las skills de `.claude/skills/` que apliquen: solo se carga sola su descripción, así que invoca o lee las que correspondan. Lee del código solo lo que la tarea toca.
4. **Plan.** Presenta qué harás: archivos que cambian, enfoque, con qué comandos se verifica, tamaño y presupuesto (o `sin presupuesto` si no puedes dar uno acertado). Si anticipas superar el presupuesto, dilo aquí.
5. ✋ **Aprobación del plan.** Sin ella no implementas.
6. **Implementar delegando.** Divide el plan en encargos pequeños y dáselos a sub-agentes con el modelo más pequeño que alcance y Effort en Low. Cada encargo usa `plantillas/encargo-subagente.md` y debe ser **extremadamente detallado**: el sub-agente no debe tener que adivinar nada. Ese nivel de detalle significa escribir la sucesión de pasos a seguir para lograr el objetivo y, donde haya que respetar una lógica, incluir pseudocódigo. Si un encargo es tan chico que explicarlo cuesta más que hacerlo, hazlo tú.
7. **Revisar lo que devuelve el sub-agente.**
   1. **Automático:** corre los comandos de verificación del proyecto de la tarea (sección 4 del router). Si el proyecto no tiene linter o escáner de seguridad, dilo en la entrega.
   2. **Lista F (sobre el diff):**
      - ¿Cumple cada criterio de aceptación?
      - ¿Valida entradas, protege datos y secretos, respeta permisos? (OWASP Top 10)
      - ¿Agrega dependencias? ¿Son necesarias y confiables?
      - ¿Es simple, legible y sigue las convenciones del proyecto?
      - ¿Toca algo fuera del alcance de la tarea o de su proyecto?
   3. **Si no pasa:** devuelve al sub-agente una lista de correcciones, cada una con *archivo, qué está mal, qué se espera*. Máximo 2 rondas de corrección por encargo; si sigue fallando, corrígelo tú o replantea el encargo.
8. **Desvío.** Si en cualquier momento la implementación se aparta del plan, detente y haz la pregunta fija: *"¿Esto cambia los criterios de aceptación o el alcance?"*. Si es sí, actualiza tarea o Iniciativa con aprobación y sigue con el nuevo objetivo; si hace falta una tarea nueva, propónsela a quien planificó la Iniciativa, que es quien la crea. Haz lo mismo si vas a superar el presupuesto.
9. **Pruebas costosas.** No las corras razonando. Busca un runbook en `sdlc/runbooks/`; si no hay, redáctalo con `plantillas/runbook.md` y pide aprobación. Lo corre un humano u otro agente con la sub-skill `fases/runbook.md`.
10. **Ofrecer revisión de código** al colaborador, siempre, antes de cerrar.
11. **Términos nuevos.** Si al implementar apareció un nombre del dominio que no está en el glosario, señálalo en la entrega y propón agregarlo (término y definición en una línea). Mientras no se apruebe, no lo uses en textos para el colaborador.
12. ✋ **Entrega.** Cada vez que la tarea pase a `en revisión`:
    1. Pasa `Estado` a `en revisión` en el seguimiento y anota el consumo real.
    2. **Publica la rama** (router, "Publicar una rama").
    3. **Avisa al colaborador que `<id>` está lista para revisar**, junto con la entrega, los términos nuevos, el consumo real y el enlace de la comparación.

    El colaborador revisa y decide:
    - **Aprobada:** pásala a `terminada` en el seguimiento. Suma los términos aprobados a `sdlc/glosario.md`. Si todas las demás tareas de la Iniciativa están `terminada` o `cancelada` (salvo en `BAU`, que nunca se cierra), pasa la Iniciativa a `terminada`. Si esto cambió archivos, haz commit y push en la misma rama. Avisa que ya puede crear el PR.
    - **Rechazada:** vuelve a `en curso` y cuenta la iteración (máximo 3; después se cambia el enfoque). Sigue en la misma rama.

## Bloquear o cancelar una tarea
Puede pasar en cualquier momento del ciclo. En ambos casos, escribe el estado y el `Motivo` en el seguimiento.

- **`bloqueada`:** anota también qué hace falta para desbloquearla. Si la tarea tiene rama, haz commit y push con el trabajo a medias, para no perderlo. Al retomarla, vuelve a `en curso` en la misma rama; no cuenta como iteración.
- **`cancelada`:** con archivos, el estado tiene que llegar a `main`: haz el cambio en la rama de la tarea (créala como en el paso 1 si no existe) y publícala. Con un proveedor, basta con el estado; si la tarea tiene rama, no la publiques sin preguntar. Si la rama tiene cambios a medias además de los de `sdlc/`, adviértelo y pregunta qué hacer antes de que el colaborador haga el merge. Nunca borres la rama ni descartes cambios por tu cuenta. Si con esto todas las tareas de la Iniciativa quedan `terminada` o `cancelada` (salvo en `BAU`), pasa la Iniciativa a `terminada`.

## Crear skills del proyecto
Cuando un tipo de implementación se repite (por ejemplo, "crear un endpoint", "agregar una pantalla"), propone convertirlo en una skill para que los próximos encargos sean más baratos y consistentes.
1. Basa la skill en las convenciones y en **ejemplos reales** del proyecto, no en estilo genérico. En un monorepo, di a qué proyecto aplica.
2. Usa `plantillas/skill-proyecto.md`: cuándo usarla, pasos, convenciones, un ejemplo concreto y cómo verificar.
3. ✋ Pide aprobación antes de guardarla en `.claude/skills/<slug>/SKILL.md`.
4. Desde entonces, cítala en los encargos a sub-agentes en vez de repetir las convenciones.
