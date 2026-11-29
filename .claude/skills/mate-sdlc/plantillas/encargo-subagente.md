# Encargo para sub-agente

Modelo: <el más pequeño que alcance> — Effort: Low

## Objetivo
<una sola cosa, en una línea>

## Contexto mínimo
- Tarea: <archivo de la tarea>
- Lee solo: <archivos exactos>
- Sigue: `CLAUDE.md` / `AGENTS.md` y la skill <.claude/skills/...>

## Qué hacer
<sucesión de pasos para lograr el objetivo, en orden>
1. <paso concreto: archivo, función, qué cambia>
2. ...

## Lógica a respetar
<solo si hay una lógica que respetar; si no, quita esta sección>
```text
<pseudocódigo>
```

## Qué NO hacer
- No tocar: <archivos o áreas>
- No agregar dependencias sin avisar.
- No cambiar el alcance; si algo no encaja, detente y avisa.

## Criterios de aceptación que cubre
- [ ] ...

## Cómo verificar antes de devolver
- `<comando de tests/linter>`

## Qué devolver
- Lista de archivos cambiados y una línea por cambio.
- Resultado de la verificación.
- Dudas o supuestos, si los hubo.
