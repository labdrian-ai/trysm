# trysm-announce

Learned: 2026-12-14

Get a few outside people to install trysm and report what fails: one post on LinkedIn (trysm-announce-1, -8). Type: feature on the project's technology; no code of the product changes.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

No new technology and no new skill.

## Why

trysm is public and what a stranger meets first was checked before announcing it (trysm-launch-gaps-1). Read on 2026-12-14: the newest release is v6.6.1 and the repository has 0 stars. `andresfrei/playbook`, which trysm depends on, has 1 star and no Discussions, so its community is not a way to reach people.

## The post

- In Spanish with voseo, written for LinkedIn readers (trysm-announce-9), in `post.md` of this folder, as plain text within 3,000 characters, the limit of a LinkedIn post ([LinkedIn Help](https://www.linkedin.com/help/learning/answer/a528176), read through a web search on 2026-12-14).
- It says first what trysm does: its builder is held to a spec, a review is stored for each commit, and it asks before it writes code. Then the measured result of the ask-first rule (trysm-announce-3, [report](../trysm-ask-first/report.md)), with its limits: on the task whose prompt leaves requirements out it asked in 9 of 9 runs and no defect was counted; it also asked in 8 of 9 runs of the task meant to leave nothing out; 18 runs, measured on 2026-12-10 on trysm 4.3.7 with the rule added and Claude Code 2.1.340.
- It says that an earlier version showed no difference in defects against playbook alone and gentle-ai, with its caveat (trysm-announce-6).
- It states that trysm runs on Linux only and needs the playbook plugin, gives the three install commands of the root `README.md`, and says where to report: the bug form of the repository, or a comment on the post.

## r/ClaudeCode

The post went there first (trysm-announce-2): the moderators removed it within about a minute, with no rule named. LinkedIn replaces it, and their answer is not waited for (trysm-announce-8).

## Out of scope

- r/ClaudeCode, Show HN, awesome-claude-code, Anthropic's plugin directory and other channels (trysm-announce-8).
- A video or an animation, and paid promotion.
- Changing the product before the post, and measuring the ask-first rule again: the post names the version the number comes from.
- macOS (trysm-launch-45) and the move to `kadiacompany` (trysm-launch-8).

## Units

| Unit | What | Check |
|---|---|---|
| U1 | The rules of r/ClaudeCode. Done; they no longer apply (trysm-announce-8). | None. |
| U2 | The draft of the post for LinkedIn. | Each sentence of `post.md` that states a fact about trysm has its source (a file of this repository) listed under the draft; the three commands as the post writes them, run with a `PATH` and a `HOME` of its own, end with `claude plugin list` showing `trysm@trysm` enabled at the newest release; the post is within 3,000 characters; the owner accepts the text. |
| U3 | The owner posts it from their LinkedIn account. | Progress holds the URL, the date, and the counts of that day: stars, open issues, and downloads of the release files. |
| U4 | 14 days after the post: the reports are answered (trysm-announce-4). | Counted on day 14: every comment or issue that reports a failure has a reply and a GitHub issue; Progress holds the number of reports and the counts of U3 again. The counts are recorded, not a target; downloads include the project's own CI runs. |

## Done when

The check of U4 is met.

## Progress

- U1, 2026-12-14: done; the rules it quoted are in the git history of this spec.
- U2, 2026-12-14: `post.md` drafted with its sources. The three commands, run with an empty `HOME`, a `PATH` of its own and `GIT_SSH_COMMAND=false`, ended with `claude plugin list` showing `trysm@trysm` 6.6.1 (the newest release) and `playbook@playbook` 5.11.2 enabled. Accepted by the owner (trysm-announce-6). Next: U3.
- U3, 2026-12-14: the owner posted it, and within about a minute the page said that the moderators of r/ClaudeCode had removed it, with no rule named. The post showed its Markdown as plain text. U3 is not done. Next: the answer of the moderators (trysm-announce-7). Counts at 22:26 UTC: 0 stars; 1 open issue (#293, older than the post); 286 downloads of release files over 34 releases, 4 of them of v6.6.1, the newest. U4 has no date until a post stays up.
- U2, 2026-12-14, for LinkedIn (trysm-announce-8, -9): `post.md` redrafted in Spanish, 1,809 characters. The three commands, run with an empty `HOME`, a `PATH` of its own and `GIT_SSH_COMMAND=false`, ended with `claude plugin list` showing `trysm@trysm` 6.6.2 (the newest release) and `playbook@playbook` 5.11.2 enabled. Accepted by the owner (trysm-announce-10). Next: U3.
