# trysm-announce

Learned: 2026-12-14

Get a few outside people to install trysm and report what fails: one post in r/ClaudeCode (trysm-announce-1, -2). Type: feature on the project's technology; no code of the product changes.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

No new technology and no new skill.

## Why

trysm is public and what a stranger meets first was checked before announcing it (trysm-launch-gaps-1). Read on 2026-12-14: the newest release is v6.6.1 and the repository has 0 stars. `andresfrei/playbook`, which trysm depends on, has 1 star and no Discussions, so its community is not a way to reach people.

## The post

- In English, in `post.md` of this folder.
- It says first what trysm does: its builder is held to a spec, a review is stored for each commit, and it asks before it writes code. Then the measured result of the ask-first rule (trysm-announce-3, [report](../trysm-ask-first/report.md)), with its limits: on the task whose prompt leaves requirements out it asked in 9 of 9 runs and no defect was counted; it also asked in 8 of 9 runs of the task meant to leave nothing out; 18 runs, measured on 2026-12-10 on trysm 4.3.7 with the rule added and Claude Code 2.1.340.
- It explains how Claude Code was used and what was learned, as the sub asks of a standalone post (below).
- It states that trysm runs on Linux only and needs the playbook plugin, gives the three install commands of the root `README.md`, and says where to report: the bug form of the repository, or a comment on the post.

## Rules of r/ClaudeCode

Copied by the owner from the sub's rules page and read on 2026-12-14. Those that bear on posting one's own project:

- "Projects & Showcases": "Simple project sharing belongs in the weekly showcase thread. Standalone Built with Claude Code posts must be detailed and explain what you built, how Claude Code was used, and what you learned."
- "No Spam or Low-Effort Promotion": "No referral links, affiliate codes, account selling, shared subscriptions, disguised ads, or repeated promotion."
- "Use the Right Flair": "Choose the flair that best matches your post. Misleading or incorrect flairs may be changed or removed."
- "Stay On Topic": "Posts must be about Claude Code. General Claude or AI discussion belongs elsewhere."
- "Add Context": "Questions, complaints, comparisons, and bug reports need enough detail to be useful. Include examples, errors, prompts, logs, or reproduction steps when relevant."
- "Use Megathreads When Required": "Use pinned megathreads for topics assigned to them, such as outages, usage limits, common issues, and weekly showcases."

None forbids the post, so trysm-announce-2 stands: a standalone post, detailed, with the three things "Projects & Showcases" asks for. The rules state no minimum karma or account age; a filter that the page does not state can only be seen by posting.

## Out of scope

- Show HN, awesome-claude-code, Anthropic's plugin directory and other channels (trysm-announce-2).
- A video or an animation, and paid promotion.
- Changing the product before the post, and measuring the ask-first rule again: the post names the version the number comes from.
- macOS (trysm-launch-45) and the move to `kadiacompany` (trysm-launch-8).

## Units

| Unit | What | Check |
|---|---|---|
| U1 | The owner reads the rules of r/ClaudeCode in a browser, since Reddit refuses automated reads, and whether their account may post there. | This spec quotes each rule about posting one's own project, with the date read, and says whether the account meets them. A rule that forbids the post reopens trysm-announce-2. |
| U2 | The draft of the post, written after U1. | Each sentence of `post.md` that states a fact about trysm has its source (a file of this repository) listed under the draft; the three commands as the post writes them, run with a `PATH` and a `HOME` of its own, end with `claude plugin list` showing `trysm@trysm` enabled at the newest release; each rule of U1 is met; the owner accepts the text. |
| U3 | The owner posts it from their account. | Progress holds the URL, the date, and the counts of that day: stars, open issues, and downloads of the release files. |
| U4 | 14 days after the post: the reports are answered (trysm-announce-4). | Counted on day 14: every comment or issue that reports a failure has a reply and a GitHub issue; Progress holds the number of reports and the counts of U3 again. The counts are recorded, not a target; downloads include the project's own CI runs. |

## Done when

The check of U4 is met.

## Progress

- U1, 2026-12-14: done; the rules are above.
- U2, 2026-12-14: `post.md` drafted with its sources. The three commands, run with an empty `HOME`, a `PATH` of its own and `GIT_SSH_COMMAND=false`, ended with `claude plugin list` showing `trysm@trysm` 6.6.1 (the newest release) and `playbook@playbook` 5.11.2 enabled. Accepted by the owner (trysm-announce-6). Next: U3.
- U3, 2026-12-14: the owner posted it, and within about a minute the page said that the moderators of r/ClaudeCode had removed it, with no rule named. The post showed its Markdown as plain text. U3 is not done. Next: the answer of the moderators (trysm-announce-7). Counts at 22:26 UTC: 0 stars; 1 open issue (#293, older than the post); 286 downloads of release files over 34 releases, 4 of them of v6.6.1, the newest. U4 has no date until a post stays up.
