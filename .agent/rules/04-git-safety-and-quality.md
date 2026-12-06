# Git, Safety and Quality

- Branch per issue: `issue/<number>-short-name`. Commits and PRs reference the issue (`Closes #<number>`). Conventional Commits (`feat(infra): ...`, `fix(backend): ...`). Open a PR after each issue passes its verification.
- Never commit secrets, state files, private keys, `.env`, vault passwords. Keep `.gitignore` current.
- Ask for confirmation before: `tofu destroy`, deleting volumes/images, `rm -rf` outside the repo, changing host-level libvirt networks other than `jobboard-net`, `sudo` commands on the host.
- Prefer small, reviewable diffs. Do not refactor unrelated files.
- After finishing an issue: comment on the GitHub issue (what changed, what was verified and how, deviations). Use `gh issue comment`.
- If something in an issue is impossible or wrong, stop, explain, propose an alternative, and record the deviation in an issue comment. Do not silently change scope.
- Language of code, comments and docs: English.
