---
description: Find the next unblocked open GitHub issue and implement it
---

# /next-issue

1. List open issues in order: `gh issue list --state open --limit 100 --json number,title,labels,milestone,body`.
2. Skip issues labelled `blocked`. For each remaining issue (lowest `[ISSUE-NN]` first), read its "Depends on: #x, #y" line and check that every dependency is `CLOSED`.
3. Pick the first issue whose dependencies are all closed. Tell me which one you picked and why.
4. Run the `/work-issue` workflow for that issue number.

Do not start a second issue in the same run. If no issue is eligible, report what is blocking the open ones.
