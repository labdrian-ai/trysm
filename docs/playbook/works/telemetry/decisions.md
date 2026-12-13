# Decisions of telemetry

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| telemetry-1 | 2026-12-13 | The work measures the cost of the agent workflow and the health of the flow, in one report. Offered and not chosen: the health of the flow alone; cost alone; usage data from other people's installs (opt-in). | labdrian | "Las dos" |
| telemetry-2 | 2026-12-13 | The report is for the owner: a tool of the repository that he runs by hand, not deployed and not in the plugin; nothing is sent anywhere. Offered and not chosen: a `trysm` verb that anyone runs on their own logs. | labdrian | "Solo para vos, en el repo (Recomendado)" |
| telemetry-3 | 2026-12-13 | The work reads only what is already recorded. New recording, such as a log of the hooks' decisions or a failure kind in the workflow log, is built only in a later unit, and only if the baseline shows the gap. Offered and not chosen: adding the recording in this work from the start. | labdrian | "Solo lo que ya se graba (Recomendado)" |
| telemetry-4 | 2026-12-13 | The report answers four questions: the cost by role and by unit; the yield of the reviews; the fix rounds by unit; how workflows and role chains end. Hook latency stays with `tools/session-baseline` (trysm-efficiency-3). | labdrian | "Rendimiento de las reviews (Recomendado), Rondas de arreglo por unidad (Recomendado), Workflows y role-chains (Recomendado), Costo por rol y por unidad (Recomendado)" |
| telemetry-5 | 2026-12-13 | The spec is accepted: four questions, only data that already exists, a report that prints counts and category keys and never the text of a finding, a command, an output or a path, a baseline as the first unit, and the later units written from its numbers. | labdrian | "Aceptar (Recomendado)" |
