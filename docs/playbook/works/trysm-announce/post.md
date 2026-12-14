# Post for LinkedIn

Accepted, not posted (trysm-announce-10). Paste the text of the block as it is.

```text
Le pedís algo a un agente de IA, falta un dato, y en vez de preguntarte lo completa por su cuenta. Para eso armé trysm.

Es un plugin de Claude Code para quien desarrolla sin un equipo al lado:

→ Pregunta antes de escribir código. Primero lee el repositorio y, si algo que cambia el resultado no está definido, pregunta y espera.

→ Construye contra una spec. Suma agentes separados para construir y revisar, y el que construye no arranca si el pedido no cita una parte de la spec.

→ Deja registro de las revisiones de cada commit. En un repo que ya las tiene, si a un commit le falta algo, frena al agente antes de terminar y le dice con qué comando resolverlo.

Se apoya en playbook, un plugin que no es mío, que define cada cambio antes de construirlo y guarda tus decisiones.

Lo medí con un benchmark chico y propio. Cuando al pedido le faltaban requisitos, preguntó antes de tocar código en 9 de 9 corridas y no se le contó ningún defecto. El costo: con un pedido pensado para estar completo, también preguntó en 8 de 9. Son 18 corridas sobre tres modelos, del 10/12/2026, con trysm 4.3.7 más esa regla y Claude Code 2.1.340.

Lo que no puedo afirmar es que genere menos defectos que otras opciones. Comparé una versión anterior con playbook solo y con gentle-ai en siete tareas chicas y no hubo diferencia (además, los tres cargaban mis reglas globales).

Ahora necesito que lo pruebe gente que no sea yo y me cuente qué se rompe. Funciona solo en Linux (amd64 o arm64):

claude plugin marketplace add andresfrei/playbook
claude plugin marketplace add labdrian-ai/trysm
claude plugin install trysm@trysm

Es open source, con licencia MIT: https://github.com/labdrian-ai/trysm
Si algo falla, abrí un reporte en el repo o dejame un comentario.

#ClaudeCode #DesarrolloDeSoftware #InteligenciaArtificial
```

## Sources

Each statement about trysm, and the line of this repository it comes from.

| Statement | Source |
|---|---|
| Plugin for one developer, on top of playbook; what each one does | `README.md`, line 3 |
| MIT license | `README.md`, "License" |
| Asks before it writes code | `README.md`, "Asks before it writes code" |
| The builder is held to a spec | `README.md`, "Holds its builder to a spec" |
| Asks for a missing review | `README.md`, "Asks for a missing review" |
| Separate agents that build and review | `README.md`, "How work flows" |
| 9 of 9, 8 of 9, 18 runs, date, versions | `../trysm-ask-first/report.md`, "U2: with the rule in the plugin" |
| No difference on seven tasks, owner's rules loaded | `../peer-benchmark/report.md`, "Correction"; `../../product.md`, "Quality claim" |
| Linux only, amd64 or arm64; playbook installed with it | `README.md`, "Install" |
| The three commands | `README.md`, "Install"; run on 2026-12-14 in an empty home |
