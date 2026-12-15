# Post for LinkedIn

Accepted, not posted (trysm-announce-11): one image with a caption. The image is not in the repository; on 2026-12-15 it was `~/Downloads/trysm-infografia-v4.png` on the owner's `homelab`, in the labdrian.dev brand.

## Caption

Paste the text of the block as it is.

```text
Armé agentes para Claude Code y no usó ninguno. Lo que cambió el resultado fue mucho más simple.

Para probar trysm (Linux):

claude plugin marketplace add andresfrei/playbook
claude plugin marketplace add labdrian-ai/trysm
claude plugin install trysm@trysm

Más letra chica: medí con tres modelos. Una versión anterior no mostró diferencia en defectos contra playbook solo ni gentle-ai (los tres cargaban mis reglas globales).

Contame qué se rompe: https://github.com/labdrian-ai/trysm
```

## Text of the image

- Header: AL, labdrian.dev.
- "[ trysm ] para Claude Code"
- "PREGUNTA antes de escribir."
- "El pedido era importar los precios de un proveedor. No escribió nada: primero quiso saber qué pasa si algo falla."
- Panel "session t8-price-import, pregunta real, traducida y resumida": "Si la línea 40 trae un precio mal, ¿qué pasa con las 38 filas buenas?" 01 todo o nada (recomendado), 02 aplicar hasta el error, 03 saltear las filas malas y avisar.
- "9/9 preguntó antes de escribir. Sin la regla, 2/9." "0 defectos contados. Sin la regla, 20." "8/9 preguntó aun cuando el pedido parecía completo. Es el costo."
- "Benchmark propio y chico: 9 corridas por ronda, tres modelos, diciembre 2026. Entre rondas también cambió la versión."
- "github.com/labdrian-ai/trysm", "solo Linux, usa playbook, que no es mío".

## Sources

| Statement | Source |
|---|---|
| Asks before it writes code | `README.md`, "Asks before it writes code" |
| Built agents, none was used; 2 of 9 and 20 defects without the rule | `../trysm-ask-first/report.md`, "U1: as released" |
| 9 of 9, no defect, 8 of 9, three models, 9 runs a round, versions differ | `../trysm-ask-first/report.md`, "U2: with the rule in the plugin" |
| No difference on seven tasks, owner's rules loaded | `../peer-benchmark/report.md`, "Correction"; `../../product.md`, "Quality claim" |
| Linux only; playbook needed; the three commands | `README.md`, "Install"; run on 2026-12-14 in an empty home |
| The quoted question and its options | Run of 2026-12-10 outside the repository, `~/peer-benchmark-runs/trysm/t8-price-import/opus/1/turn-0.jsonl`; original below |

The original question, as the run wrote it:

> **Question 1 of ~3 (partial failure):** Suppose line 40 of the weekly file has a bad price, like `abc` or `-5`. What should happen to the 38 good rows above it?
>
> - **(Recommended) All or nothing.** Check the whole file first. If any row is bad, change no prices and return an error that wraps `ErrInvalid` and gives the line number.
> - **Apply up to the error.** Keep the rows before the bad line and stop there.
> - **Skip bad rows.** Apply every good row, then return an error that lists the bad lines.
