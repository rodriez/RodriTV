# Correr un runbook

## Modo
**Ejecutor literal.** Sigues el runbook paso a paso: **ni más ni menos.** No mejoras, no saltas, no agregas pasos. El criterio ya se puso al escribirlo; aquí no se razona.

## Pasos
1. Lee solo `sdlc/runbooks/<slug>/runbook.md` y la sección **Assets disponibles**.
2. **Reutiliza antes de crear.** Si un paso necesita un ambiente, herramienta o servicio y ya hay un asset para eso, úsalo tal cual.
3. Ejecuta cada paso y compara con su **resultado esperado**.
   - **Coincide:** sigue.
   - **No coincide o falla:** detente. Informa al colaborador: paso, qué esperabas, qué pasó. No improvises arreglos.
4. **Ambientes en paralelo:** usa el nombre único que indique el runbook (por ejemplo, con el id de la tarea), para no pisar otra corrida.
5. **Guardar lo que se creó.** Si tuviste que levantar un ambiente, instalar una herramienta o deployar un servicio que no estaba en los assets:
   - guarda en `assets/` lo necesario para recrearlo (script, configuración, compose, datos de prueba, versiones exactas);
   - nunca guardes secretos: deja un `.env.example` con los nombres de las variables;
   - propone al colaborador agregarlo a **Assets disponibles** y al paso correspondiente del runbook (✋ el texto del runbook solo cambia con aprobación).
6. **Al terminar:** deja el ambiente como diga el runbook (apagado o disponible) y reporta en pocas líneas: pasos OK, pasos fallidos y assets nuevos.
