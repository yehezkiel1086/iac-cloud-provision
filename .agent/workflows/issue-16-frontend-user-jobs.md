---
description: ISSUE-16 Frontend job board and application flow for regular users
---

# ISSUE-16: User job board

**Phase:** 2 App | **Depends on:** 15, 11 | **Labels:** `frontend`

## Pages
- `/jobs`: search and filters (query, location, type), paginated cards/table, skeleton + empty + error states.
- `/jobs/[id]`: job detail, attachment download links, "Apply" button (login required) opening a dialog/form with cover letter and optional CV upload (client-side size/type check mirroring backend).
- `/applications`: my applications with status badges (pending/reviewed/accepted/rejected) and a withdraw action for pending ones (confirm dialog).

## Tasks
1. Server components for list/detail where practical, client components for forms. Debounced search input, URL-synced filters.
2. API hooks/functions for all endpoints from ISSUE-11 with typed responses.
3. UX: toasts on success/failure, disabled buttons during submit, 409 "already applied" handled gracefully.
4. Playwright smoke test: login as user -> search job -> apply -> see application listed.

## Acceptance criteria
- [ ] Full user journey works against the running backend.
- [ ] Layout responsive down to 375 px.
- [ ] Lint, typecheck, tests, build pass.

## Verification
```
cd frontend && npm run lint && npm run typecheck && npm run test && npm run build
```

## Definition of done
Update STATUS.md, commit `feat(frontend): add job board and application flow`.
