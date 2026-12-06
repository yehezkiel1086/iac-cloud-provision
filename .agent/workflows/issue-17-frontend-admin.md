---
description: ISSUE-17 Frontend admin dashboard: jobs, uploads, users and application actions
---

# ISSUE-17: Admin dashboard

**Phase:** 2 App | **Depends on:** 16, 12 | **Labels:** `frontend`, `admin`

## Pages (all under `/admin`, role-guarded)
- `/admin`: overview cards (total jobs, published, users, pending applications) - compute from existing endpoints, or add a small stats endpoint to the backend if needed (then note it in STATUS.md and update OpenAPI).
- `/admin/jobs`: table with search, publish toggle, edit, delete (confirm). `/admin/jobs/new` and `/admin/jobs/[id]/edit` forms including attachment upload (drag-and-drop or file input, list with delete).
- `/admin/users`: table of users with expandable rows showing each user's applications (job title, status, date). Actions: change application status (select), download CV, activate/deactivate user, delete user (confirm). Prevent self-deactivate/delete in the UI too.

## Tasks
1. Reusable `DataTable` (shadcn table) with pagination and loading states.
2. Forms with zod validation; optimistic updates with rollback on failure for status changes.
3. Toasts and confirm dialogs for destructive actions.
4. Playwright smoke test: admin login -> create job with attachment -> publish -> user applies -> admin sets status to `accepted`.

## Acceptance criteria
- [ ] Every admin function from ISSUE-12 is reachable from the UI.
- [ ] Non-admin cannot see admin navigation or routes.
- [ ] Lint, typecheck, tests, build pass.

## Verification
```
cd frontend && npm run lint && npm run typecheck && npm run test && npm run build
```

## Definition of done
Update STATUS.md, commit `feat(frontend): add admin dashboard`.
