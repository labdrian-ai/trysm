# Decisions of builder-guard-fail-closed

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| builder-guard-fail-closed-1 | 2026-12-16 | Of the improvements found in the Claude Code releases up to 2.1.348, the first one is built: the plugin's builder guard blocks when the engine is installed and fails, and with no engine everything stays as it is. Offered and not chosen: eval cases with `claude plugin eval`; this plus `engines` in `plugin.json`; nothing for now. | labdrian | "1: guard que bloquea (Recomendado)" |
| builder-guard-fail-closed-2 | 2026-12-16 | A failing engine blocks only `trysm:builder`: the hook's own command denies that launch, with a time limit of its own, and every other agent launches. Offered and not chosen: `onFailure: "block"` of Claude Code 2.1.295, which on the matcher `Agent` blocks every subagent while the engine fails and does nothing before that version; only warning. | labdrian | "Bloquear solo el builder (Recomendado)" |
| builder-guard-fail-closed-3 | 2026-12-16 | The spec is accepted with units U1 (baseline of 10 cases) and U2 (the hook denies `trysm:builder` when the engine fails). | labdrian | "Aceptar (Recomendado)" |
