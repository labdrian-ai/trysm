# Decisions of trysm-first-use

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| trysm-first-use-1 | 2026-12-15 | With both plugins and `Build mode: builder`, trysm tells the session at its start to launch `trysm:builder`, with its `Spec:` line. The guard stays on `trysm:builder` (trysm-cleanup-10). Offered and not chosen: only documenting `/trysm:role-chain`. | labdrian | "Sí, por aviso (Recomendado)" |
| trysm-first-use-2 | 2026-12-15 | The review records under `edd/` are committed, with `Risk: none`: the `role-chain` skill and the output of `review record` say so. Offered and not chosen: excluding them from git by default. | labdrian | "Commitearlos (Recomendado)" |
| trysm-first-use-3 | 2026-12-15 | The spec is accepted with units U1 to U3; U1 extends playbook-v5-convergence-27, since the guard also accepts a unit id that is a bare number. | labdrian | "Aceptar (Recomendado)" |
| trysm-first-use-4 | 2026-12-15 | The guard accepts as a unit id any word of letters, digits, `.`, `-` and `_` that starts with a letter or a digit and holds at least one digit, and still asks that it be a row of the `## Units` table. Replaces the bare number of trysm-first-use-3, after a launch citing `A3` was denied. Offered and not chosen: an optional letter and a number; only the bare number. | labdrian | "Todo id con un número (Recomendado)" |
| trysm-first-use-5 | 2026-12-15 | A unit id of the form `U1` counts in any table of the `## Units` section, as before; any other id counts only in the first table of the section, so numbered checks or dates in a later table are no units. Both reviewers of U1 reported this. Offered to no one: none of the 84 local specs holds a second table there. | agent (delegated) | — |
