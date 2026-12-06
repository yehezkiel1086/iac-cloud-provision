# jobboard-devops – Antigravity agent pack (GitHub Issues edition)

## Setup
1. Create an empty GitHub repo, clone it, and copy this pack into it (`.agent/`, `docs/issues/`, `scripts/`).
2. Install and authenticate the GitHub CLI: `gh auth login` (needs `repo` scope).
3. Create the labels, milestones and 19 issues:
   ```
   python3 scripts/create-github-issues.py --dry-run     # preview
   python3 scripts/create-github-issues.py --assignee @me
   ```
   The script is idempotent (matches `[ISSUE-NN]` titles), links dependencies as real `#N` references, and can be re-run safely. After it succeeds, `docs/issues/*.md` are only seed files; you may delete them (GitHub is the source of truth).
4. Optional: add the issues to a GitHub Project board (Projects > Add items).

## Using it in Antigravity
- Rules (`.agent/rules/*.md`): set `00-project-overview` to **Always On**; `01`–`04` Always On or Glob-scoped (`infra/**`, `backend/**`, `frontend/**`).
- `/next-issue` picks the next unblocked open issue; `/work-issue 7` works on a specific one.
- Keep terminal approval on "request review" for `tofu apply`, `tofu destroy` and any `sudo`.
- Each run ends with verification, an issue comment and a PR containing `Closes #N`.
