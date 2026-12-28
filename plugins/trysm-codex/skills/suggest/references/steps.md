# Steps of `suggest`

1. **Repository.** Read the field `repository` of `<plugin>/.codex-plugin/plugin.json` and take `<owner>/<repo>` from its URL (user-suggestions-4). With no field, or a URL that is not `https://github.com/<owner>/<repo>`, say so and stop.
2. **Gather.** Take what the conversation says for rules 1 to 4 and ask for each missing one, one question at a time. Without them, draft and send nothing.
3. **Holds for any project, one subject.** When the case holds only for the user's project (rule 5), do not send: propose one line for the user's own `AGENTS.md`, and write it only on the user's yes (R16). With two subjects (rule 6), make two issues, one at a time.
4. **Draft.** The kind is Bug or Idea. The title starts with `Bug: ` or `Idea: ` (user-suggestions-7). The body has these headings, in this order, each with its text:
   - `### What happened` (for a Bug, with the exact error text, the project's paths and names replaced)
   - `### The piece of trysm it is about`
   - `### Why it is a problem`
   - `### What you propose and what it solves`
   - For a Bug, also `### Trysm version` (field `version` of the same `plugin.json`) and `### Codex version` (`codex --version`).

   Write the body to a temp file made with `mktemp`, and the title, alone on one line, to a second one. Write each with a heredoc whose delimiter is quoted (`<<'EOF'`), so the shell changes nothing in them.
5. **`gh`.** Run `gh auth status`. When `gh` is missing or not signed in, go to step 8.
6. **Duplicates.** Run `gh issue list --repo <owner>/<repo> --state open --search '<key words>'`. On a similar issue, show its link and offer to add the user's case as a comment instead of a new issue (user-suggestions-2).
7. **Show and send.** Show the full English text, title and body, and its translation, and ask whether to send, naming `<owner>/<repo>` in the question. Only on the yes run `gh issue create --repo <owner>/<repo> --title "$(cat <title file>)" --body-file <body file>`, or `gh issue comment <number> --repo <owner>/<repo> --body-file <body file>` for a comment, and show the resulting link. The title reaches `gh` from its file, never typed into the command, where the shell runs a backtick and expands `$` and the title sent would differ from the one approved; the key words of the search go in single quotes. On a no, send nothing. When the command fails, show its message, stop, and do not retry.
8. **Without `gh`.** Show the same text and translation, and give the link `https://github.com/<owner>/<repo>/issues/new?template=<suggest-bug.yml|suggest-idea.yml>&title=<URL-encoded title>` with the body to paste, each heading's text into the form's field of the same name; the form has no field for Codex, so put the text of `### Codex version` in its field `Claude Code version`, as `codex-cli <version>`. The link never carries `labels` (user-suggestions-9).
