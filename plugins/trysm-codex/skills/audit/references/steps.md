# Steps of `audit`

1. **First run.** When `<wiki>/README.md` is missing, or has no line that starts with `Last audit:`, read [first-run.md](first-run.md) and do its steps first, in the main session, before any explorer. It writes files, so no explorer does it. After it, go on with step 2 for all three parts, whatever the argument, so that the adoption leaves the tools in order too (one-audit-11).
2. **Explore.** Launch the `auditor` agent for each part chosen (one-audit-8): with no argument, the three in ONE message (wiki, setup, tools); with an argument, only that one. Each brief names the part, copies its steps from the part below, and asks for findings in this form: a finding between two sources with both quotes, each with file and line; a finding of one source with its quote, file and line, and the number or the limit. Each brief also says: read the files of the part with one command that prints several of them with `file:line:` prefixes, and send independent calls in one message. The brief of the setup explorer also asks it to return the table of `/context` verbatim, apart from the findings: it is not a finding. Wait until all of them have ended.
3. **Cross.** Join the findings, remove duplicates, and keep the rest. For each finding, search `<wiki>/works/*/decisions.md` for a decision that already resolves it; the explorers do not read decisions, the main session crosses. When its quote is the same, the finding stays in the one table with "Already decided: <ID>" and is not asked; when the quote changed, it is a new finding (audit-decided-1). When an explorer failed, say so, go on with the others' findings, and offer to run that part again.
4. **Show.** One table with every finding: the part, the quote or quotes with file and line, the number or the limit, and your recommendation. Say why a finding is dropped; hide none. A finding marked "Already decided" is shown, not asked. When nothing was found, say so in one line. After the table, when the setup part ran, show its table of categories from `/context`; when the setup part did not run, or its `/context` failed, advise the owner to run `/context` (context-measure-1).
5. **Ask.** Resolve each finding with the owner, one at a time, as the part says. Skip those marked "Already decided". When the owner leaves a finding as it is, record it as a decision: in the open work's `decisions.md`, or in `<wiki>/works/audit-<date>/decisions.md` when none is open; the decision quotes the finding with its file, as the explorer gave it (audit-decided-1).
6. **Apply.** Make the light fixes, and the changes the owner said yes to. When the wiki part ran (no argument, `wiki`, or a first run), write in `<wiki>/README.md` one line that starts with `Last audit:`, as `Last audit: <date>, after work <last closed work>. Contradictions: <found>, <resolved>.`, replacing the previous one, without asking. Run `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>` again.
   On a first run, after writing the line "Last audit", offer the permissions wizard once with `AskUserQuestion`: run `/trysm:permissions` now (recommended), or not. On a yes, follow the skill `permissions`. Later audits do not offer it: the first run happens only once, since it writes the "Last audit" line (permissions-wizard-4).

## Wiki part

The explorer:

1. Runs `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>` and lists what it reports; it fixes nothing.
2. For each shared page (`<wiki>/*.md`), reads each statement and checks it against the code: versions against the manifests, rules of the product against the behaviour, technology against the dependencies. Checks it also against the other pages and the newest decision on the same subject.
3. **Definitions.** Checks that the wiki defines each item below, in `<wiki>/README.md`, `product.md`, `technology.md`, or the line `Checks` of the project's `CLAUDE.md`. Reports each item missing. An item marked Open on its page is not reported (delivery-versioning-1, -3, session-cost-7):
   - the product and its owner;
   - the technology and its versions;
   - how a change is checked;
   - the versioning policy: the line `Versioning:` of `technology.md`;
   - the default way of delivery: the line `Delivery default:` of `technology.md`.

   An item stays on this list only while a skill of trysm reads it.

The main session, after the table, in step 5:

- For a missing definition, proposes to define it, one at a time; the owner may leave it Open, marked Open on its page.
- For each contradiction, asks the owner to resolve it, one at a time:
  - The code is right: record the owner's answer as a decision, in the open work's `decisions.md` or, when none is open, in `<wiki>/works/audit-<date>/decisions.md`. In the same edit, update the page, write "Replaced by <ID>" at the start of the old decision's cell, and move the page's citation to the new ID.
  - The wiki is right: the code has a bug; propose the fix, to be built as any change.
  - Not known: mark the statement Open on the page.
- When a kind of contradiction was found before, such as a version bumped without `technology.md`, proposes the line that prevents it, as `close` does in its learning step.

## Setup part

The explorer runs `sh "${CLAUDE_PLUGIN_ROOT}/scripts/startup-context.sh"` in the project and reads the files it lists. It also runs `claude -p "/skill-doctor"` in the project, a command that reads, and reports the skills the report flags as loaded but never used, with no threshold of its own (one-audit-3). It also runs `claude -p "/context"` in the project, a command that reads, and returns its table of categories (system prompt, tools, MCP, custom agents, memory files, skills) and its lists of memory files, skills, and custom agents with their tokens. These numbers are not findings: no threshold of its own (one-audit-3, context-measure-1). Each finding says the level the script's table gives its piece: project, user, or plugin. For each piece it reports (one-audit-3, one-audit-5):

1. **Collisions between pieces**, with both quotes: an instruction that another file negates, a generated file whose source no longer exists (memory-rules-3).
2. **A limit of the documentation passed**, with the number: 200 lines per `CLAUDE.md`, 200 lines or 25KB of `MEMORY.md`, the session-start hook's budget. trysm sets no threshold of its own.
3. **Content that applies only sometimes**, with a proposal of the documentation's way to load it on demand: a skill, `paths:` in a rule, a `CLAUDE.md` in a subfolder, or a memory topic file. A memory topic file is proposed only for a fact, never for an order, which is an instruction Claude must always follow (memory-rules-3).
4. **Skills never used**, one finding per source of the report that has them (claude.ai sync, user, project, plugin), each listing the skills, their context cost, and the report's verdict line as the quote. The level follows the source: a plugin's skills are plugin, a project's are project, the rest are user (skill-usage-1, skill-usage-2).
5. **Orders in the auto memory.** The explorer reads the project's `MEMORY.md` and every topic file `MEMORY.md` links. Topic files do not load at startup, so it opens them itself; `startup-context.sh` does not change (memory-rules-2, memory-rules-3). It reports each line written as an order Claude must always follow (always, never, do not do X), with its quote, file, and line. Soft preferences, corrections, and facts stay in memory and are not reported; the form decides, so a correction or a memory of type feedback written as an order is reported (memory-rules-1). Claude Code 2.1.348 no longer presents `MEMORY.md` as instructions it must follow exactly, and strict rules go in `CLAUDE.md`. The proposal follows the levels (memory-rules-3): a rule for this project goes to the project's `CLAUDE.md`, or to `.claude/rules/` with `paths:` when it applies to some files only; a rule for every project is proposed for `~/.claude/CLAUDE.md`, and changed there only when the owner asks for it explicitly: choosing that destination in the question is the explicit request (one-audit-5, memory-rules-4). When the same rule is already in a `CLAUDE.md` or a rule file, the finding quotes both and proposes deleting the memory line.

When either report fails (`/skill-doctor` or `/context`), such as on Claude Code before v2.1.252 or in a session that skips feature flags, the explorer says so and the part goes on.

These are not findings: a `[[link]]` in a memory file that matches no file (memory allows it), and an instruction of the project's `CLAUDE.md` or of `~/.claude/CLAUDE.md` that differs from a rule of the plugin when it is a delegation, as R6 says, since the owner's and the project's rules win (audit-decided-1, audit-2026-11-29-3).

The main session asks about each finding, one at a time, and applies the answer: a piece of the project changes on the owner's yes; a piece of the user's level is proposed for and changed only when the owner asks for it explicitly.

On the owner's yes to a memory order, it writes the line at the destination and removes it from the memory file, in the same change; when the rule is already at the destination, it only removes the memory line (memory-rules-1, memory-rules-3). When the order is a `MEMORY.md` index line, which is also the only link to its topic file, it rewrites the line as a neutral pointer that keeps the link, instead of removing it; when the topic file held only that order, it offers to delete the file with the line, in the same yes (memory-rules-5).

For skills never used of the user, the project, or claude.ai sync, it proposes hiding them from this project's listing with the menu `/skills`, which writes `skillOverrides` to `.claude/settings.local.json`; the state `user-invocable-only` takes a skill out of the listing and keeps `/name`. For a plugin's skill it proposes `/plugin`, since plugin skills are not affected by `skillOverrides`. One finding at a time: hide all, pick which, or leave them; a "leave it" is recorded like any other (audit-decided-1).

## Tools part

The explorer:

1. Lists what is on for this repository: the plugins, with `claude plugin list`; the MCP servers and their status, with `claude mcp list`; `.mcp.json`; the skills, agents, and hooks under `.claude/`; and the rules files of other coding tools. Leaves out trysm and what Claude Code has built in, for collisions; steps 4 and 5 are the exception and do look at trysm.
2. Reads what each one says it does: its description, its instructions, and its hooks. A tool collides when it:
   - keeps the project's decisions or knowledge somewhere other than the wiki;
   - defines, closes, audits, or releases work in its own way, as a skill with the job of one of trysm's;
   - gives instructions that contradict trysm's rules or the project's;
   - asks or blocks at the same moments, such as a hook on commit or push.
3. Reports each collision with the quote of what the tool does, what of trysm it collides with, and a suggestion: turn it off for this repository, keep both with the jobs split, or leave it. Reports each server that does not connect.
4. **Plugin behind.** Reads the installed plugin's version from `claude plugin list --json`: the object whose `id` starts with `trysm@`, its `version`. Finds that marketplace's `source.repo` in `~/.claude/plugins/known_marketplaces.json` and reads its latest release with `gh release view --repo <repo> --json tagName`. Reports "plugin behind" when the installed version is lower than the release tag, with a leading `v` stripped. When `gh` is missing, not signed in, or offline, says the version could not be checked and goes on with the part (audit-plugin-updates-1, audit-plugin-updates-2).
5. **Automatic update off.** For each marketplace in `known_marketplaces.json`, decides whether automatic update is on, in the documentation's order: `autoUpdate` on its `extraKnownMarketplaces` entry in a settings file (`~/.claude/settings.json`, `.claude/settings.json`, `.claude/settings.local.json`); then `autoUpdate` on its `known_marketplaces.json` entry; then the default, which is on for Anthropic's official marketplaces (such as `claude-plugins-official`) and those added from claude.ai, and off for the rest. Reports each one that is off. When `DISABLE_UPDATES`, `DISABLE_AUTOUPDATER`, or `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` is set, in the environment or in `env` of a settings file, without `FORCE_AUTOUPDATE_PLUGINS`, reports one finding that the whole pass is off, instead of one per marketplace (audit-plugin-updates-1).

The main session asks the owner about each collision, one at a time, and applies the answer. A split of jobs is a line in the project's `CLAUDE.md` and, when the project has a wiki, a decision: in the open work's `decisions.md`, or in `<wiki>/works/audit-<date>/decisions.md` when none is open.

On plugin behind, it offers `/trysm:update` and, on the owner's yes, follows the skill `update`, which runs the marketplace and plugin update and recommends `/reload-plugins`; the audit keeps no copy of those commands (install-update-3). On a marketplace with automatic update off, it tells the owner to turn it on in `/plugin`, Marketplaces tab, since no CLI command toggles it. Both are of the user's level; the owner's yes to the offer is the explicit request one-audit-5 asks for.
