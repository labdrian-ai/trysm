# trysm-announce

Learned: 2026-12-14

Get a few outside people to install trysm and report what fails: one post on LinkedIn (trysm-announce-1, -8). Type: feature on the project's technology; no code of the product changes.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

No new technology and no new skill.

## Why

trysm is public and what a stranger meets first was checked before announcing it (trysm-launch-gaps-1). Read on 2026-12-14: the newest release is v6.6.1 and the repository has 0 stars. `andresfrei/playbook`, which trysm depends on, has 1 star and no Discussions, so its community is not a way to reach people.

## The post

- One image and a caption, in Spanish with voseo (trysm-announce-9, -11). The image follows the labdrian.dev brand; `post.md` holds the caption, the text of the image and the sources.
- It tells that trysm asks before it writes code, with a real question from a benchmark run, and the measured result of that rule with its limits (trysm-announce-3, [report](../trysm-ask-first/report.md)). It no longer says that the builder is held to a spec or that a review is stored for each commit (trysm-announce-11).
- The caption says that an earlier version showed no difference in defects against playbook alone and gentle-ai, with its caveat (trysm-announce-6).
- The image states that trysm runs on Linux only and needs the playbook plugin; the caption gives the three install commands of the root `README.md`; both say where to report.
- The caption is within 3,000 characters, the limit of a LinkedIn post ([LinkedIn Help](https://www.linkedin.com/help/learning/answer/a528176), read through a web search on 2026-12-14).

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
| U2 | The image and the caption of the post for LinkedIn. | Each fact about trysm in the image and the caption has its source listed in `post.md`: a file of this repository, or for the quoted question the run it comes from with its original text; the three commands as the caption writes them, run with a `PATH` and a `HOME` of its own, end with `claude plugin list` showing `trysm@trysm` enabled at the newest release; the caption is within 3,000 characters; the owner accepts both. |
| U3 | The owner posts it from their LinkedIn account. | Progress holds the URL, the date, and the counts of that day: stars, open issues, and downloads of the release files. |
| U4 | 14 days after the post: the reports are answered (trysm-announce-4). | Counted on day 14: every comment or issue that reports a failure has a reply and a GitHub issue; Progress holds the number of reports and the counts of U3 again. The counts are recorded, not a target; downloads include the project's own CI runs. |

## Done when

The check of U4 is met.

## Progress

- U1, 2026-12-14: done; the rules it quoted are in the git history of this spec.
- U2, 2026-12-14: `post.md` drafted with its sources. The three commands, run with an empty `HOME`, a `PATH` of its own and `GIT_SSH_COMMAND=false`, ended with `claude plugin list` showing `trysm@trysm` 6.6.1 (the newest release) and `playbook@playbook` 5.11.2 enabled. Accepted by the owner (trysm-announce-6). Next: U3.
- U3, 2026-12-14: the owner posted it, and within about a minute the page said that the moderators of r/ClaudeCode had removed it, with no rule named. The post showed its Markdown as plain text. U3 is not done. Next: the answer of the moderators (trysm-announce-7). Counts at 22:26 UTC: 0 stars; 1 open issue (#293, older than the post); 286 downloads of release files over 34 releases, 4 of them of v6.6.1, the newest. U4 has no date until a post stays up.
- U2, 2026-12-14, for LinkedIn (trysm-announce-8, -9): `post.md` redrafted in Spanish, 1,809 characters. The three commands, run with an empty `HOME`, a `PATH` of its own and `GIT_SSH_COMMAND=false`, ended with `claude plugin list` showing `trysm@trysm` 6.6.2 (the newest release) and `playbook@playbook` 5.11.2 enabled. Accepted by the owner (trysm-announce-10). Next: U3.
- U2, 2026-12-15: after an English text, a Spanish text, a carousel and three infographics, the owner accepted an image in the labdrian.dev brand with a caption of 487 characters (trysm-announce-11). Next: U3.
- U3, 2026-12-15: the owner posted it on LinkedIn: https://lnkd.in/p/dWBu-2-k (the link answers 200). The post's id carries its creation time, 14:32 UTC. Counts at 14:36 UTC, four minutes after: 0 stars; 0 open issues; 300 downloads of release files over 37 releases, 2 of them of v6.7.0, the newest (286 over 34 releases on 2026-12-14). U3 is met. Next: U4 on 2026-12-29, 14 days after the post.
- Update path, 2026-12-15: a user who installed before runs `claude plugin update trysm@trysm`; on this machine it took the user-scope install from 4.1.0 to 6.7.0, refreshing the marketplace on its own. A fresh install of v6.7.0 and a session after the update were not run.
- U4, 2026-12-29, day 14: 0 stars; 0 open issues, and none created since 2026-12-14; 530 downloads of release files over 69 releases, the trials included, 0 of them of v7.15.0, the newest. No report came through GitHub. The comments of the LinkedIn post were not read: only the owner sees them from their account. Next: the owner says whether a comment reports a failure; with none, U4 is met with 0 reports.
