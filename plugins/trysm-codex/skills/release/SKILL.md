---
name: release
description: Release a new version of the project. Sets the version, commits, and drafts the release notes; tagging, pushing, and publishing are left to the owner.
argument-hint: "[version]"
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The owner runs `$trysm:release` or asks for a release, or says yes when `close` recommends a version (agent-runs-skills-1). Never because the work looks ready.

## Rules

- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Steps

1. Find where the project declares its version, as the line `Versioning:` of `<wiki>/technology.md` says (delivery-versioning-3), or else the manifest files of its technology. When the line says never, stop and tell the owner. Read the current version and the last tag with `git describe --tags --abbrev=0`.
2. Take the version from the owner's request, or propose one by Semantic Versioning from the changes since the last tag: MAJOR breaks an existing use, MINOR adds, PATCH fixes. Name the number each kind gives from the current version next to it, such as "PATCH: 5.5.1" from 5.5.0 (audit-decided-4). Ask the owner to confirm it.
3. On a branch, change the version in each file that declares it, and commit `chore: release <version>`.
4. Draft the release notes: what changed, in a few lines per change, and for a MAJOR version how to move from the one before. They cover every work closed since the last tag from step 1 (release-cadence-1). A work counts when a file of its folder `<wiki>/works/<work>/` changed in `git log <last tag>..HEAD`; with no tag, every closed work counts. Each work's notes come from its spec's "What and why" and the commits that built it; changes with no work, such as an audit's fixes, come from the commits. The draft names each work it covers. Show them.
5. Tell the owner the commands left, which are theirs to run or approve: push the branch, open and merge the pull request, then `git tag v<version>` on the merge, `git push origin v<version>`, and `gh release create v<version>` with the notes.

## Output

- The version, the files changed, the commit, the notes, and the commands left for the owner.
