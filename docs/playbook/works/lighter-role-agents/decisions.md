# Decisions of lighter-role-agents

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| lighter-role-agents-1 | 2026-12-23 | Of what is new in Claude Code up to 2.1.357, the first improvement built is lighter role agents: `effort: medium` in `builder`, `sweeper`, `reviewer` and `verifier`, and `omitClaudeMd` in `reviewer` and `verifier`, measured before and after. Offered and not chosen: a benchmark of trysm on the 5.6 models; a mod with a panel of the unit, the context and the pending reviews. | labdrian | "Agentes más livianos (Recomendado)" |
| lighter-role-agents-2 | 2026-12-23 | The spec is accepted with U1 (baseline of 12 runs in a scratch copy of the plugin) and U2 (the generator writes the fields, `omitClaudeMd` only in the roles U1 supports). Offered and not chosen: only `effort`, with no measurement. | labdrian | "Aceptar (Recomendado)" |
| lighter-role-agents-3 | 2026-12-23 | The runs of U1 use the home of the owner and this checkout, not a home of their own as a benchmark cell does: the `CLAUDE.md` files of the owner and the hook on shell tools are what U1 measures. `MEMORYCARD_DB` names a copy of the store. | agent (delegated) | — |
| lighter-role-agents-4 | 2026-12-23 | An agent that omits the `CLAUDE.md` files says so in its description, and asks there for the project rules its brief has to carry: the description is the only text of the agent that the session that launches it reads. | agent (delegated) | — |
