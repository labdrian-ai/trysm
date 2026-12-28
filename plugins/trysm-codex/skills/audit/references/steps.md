# Steps of `audit`

1. **First run.** When `<wiki>/README.md` is missing, or has no line that starts with `Last audit:`, read [first-run.md](first-run.md) and do its steps first, in the main session, before the explorer. It writes files, so the explorer does not do it. After it, go on with step 2.
2. **Explore.** Launch the `auditor` agent once (one-audit-8). Its brief copies the steps of the explorer below and asks for findings in this form: a finding between two sources with both quotes, each with file and line; a finding of one source with its quote, file and line, and the number or the limit. The brief also says: read the files with one command that prints several of them with `file:line:` prefixes, and send independent calls in one message. Wait until it has ended.
3. **Cross.** Join the findings, remove duplicates, and keep the rest. For each finding, search `<wiki>/works/*/decisions.md` for a decision that already resolves it; the explorer does not read decisions, the main session crosses. When its quote is the same, the finding stays in the one table with "Already decided: <ID>" and is not asked; when the quote changed, it is a new finding (audit-decided-1). When the explorer failed, say so and offer to run it again.
4. **Show.** One table with every finding: the quote or quotes with file and line, the number or the limit, and your recommendation. Say why a finding is dropped; hide none. A finding marked "Already decided" is shown, not asked. When nothing was found, say so in one line.
5. **Ask.** Resolve each finding with the owner, one at a time, as below. Skip those marked "Already decided". When the owner leaves a finding as it is, record it as a decision: in the open work's `decisions.md`, or in `<wiki>/works/audit-<date>/decisions.md` when none is open; the decision quotes the finding with its file, as the explorer gave it (audit-decided-1).
6. **Apply.** Make the light fixes, and the changes the owner said yes to. Write in `<wiki>/README.md` one line that starts with `Last audit:`, as `Last audit: <date>, after work <last closed work>. Contradictions: <found>, <resolved>.`, replacing the previous one, without asking. Run `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>` again.

## The explorer and its findings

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
