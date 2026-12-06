---
description: ISSUE-14 Next.js + TypeScript + shadcn/ui frontend scaffold
---

# ISSUE-14: Frontend scaffold

**Phase:** 2 App | **Depends on:** 01 | **Labels:** `frontend`

## Tasks (in `frontend/`)
1. `create-next-app` with TypeScript, App Router, Tailwind, ESLint, `src/` dir. Set `output: "standalone"` in `next.config`.
2. Initialize shadcn/ui via the CLI; add components: button, input, label, form, card, table, dialog, dropdown-menu, select, badge, textarea, sonner (toasts), skeleton, tabs, pagination-friendly primitives.
3. Create the folder layout from rule `03-frontend-conventions.md`; set TypeScript `strict`.
4. `src/lib/api.ts`: typed fetch wrapper (base URL from `NEXT_PUBLIC_API_BASE_URL`, JSON + multipart helpers, error normalization, 401 handling). `src/types/` with models mirroring the OpenAPI spec (use `openapi-typescript` to generate if the spec exists).
5. App shell: root layout with header (logo, Jobs link, Login/Register or user menu), footer, theme (light/dark toggle optional), responsive container; placeholder home page.
6. Dev proxy: `rewrites()` in `next.config` forwarding `/api/*` to `http://localhost:8080/api/*` in development only.
7. `ecosystem.config.js` example, `.env.example`, npm scripts `lint`, `typecheck`, `build`.

## Acceptance criteria
- [ ] `npm run lint`, `npm run typecheck`, `npm run build` pass.
- [ ] `npm run dev` renders the shell; navigation works.
- [ ] Standalone output exists at `.next/standalone/server.js` after build.

## Verification
```
cd frontend && npm ci && npm run lint && npm run typecheck && npm run build
ls .next/standalone/server.js
```

## Definition of done
Update STATUS.md, commit `feat(frontend): scaffold nextjs app with shadcn/ui`.
