---
description: Implement one GitHub issue end to end (usage - /work-issue <issue number>)
---

# /work-issue <number>

Use the GitHub CLI (`gh`) as the source of truth. Replace `<number>` with the issue number I give you; if I did not give one, run `/next-issue` logic to choose.

1. Read the issue: `gh issue view <number> --comments`. Treat its Tasks, Acceptance criteria and Verification sections as the spec.
2. Check dependencies: every `#N` in "Depends on" must be closed (`gh issue view N --json state -q .state` returns `CLOSED`). If not, stop and tell me.
3. Create branch `issue/<number>-short-name` from the up-to-date default branch.
4. Post a short plan as an issue comment (`gh issue comment <number> --body-file -`), then implement the tasks. Follow all rules in `.agent/rules/`.
5. Run every command in the **Verification** section. Fix failures. If something cannot be verified (e.g. no KVM available), say so explicitly; never claim success without evidence.
6. Tick the acceptance criteria honestly. Post a comment on the issue with: what changed, verification commands run and their results, and any deviations from the issue text.
7. Commit using Conventional Commits, push the branch, and open a PR: `gh pr create --fill --body "Closes #<number>"`. Do not close the issue manually; merging the PR closes it.
8. If blocked, add the label `blocked` (`gh issue edit <number> --add-label blocked`), explain why in a comment, and stop.

Work on this ONE issue only.
