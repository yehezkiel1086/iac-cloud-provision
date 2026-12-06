# Frontend Rules (Next.js + TypeScript + shadcn/ui)

- Next.js App Router, TypeScript `strict: true`, ESLint + Prettier clean. No `any`.
- UI via shadcn/ui components (add them with the CLI; do not hand-copy). Tailwind for layout.
- Folder layout: `src/app` (routes), `src/components` (ui + feature components), `src/lib` (api client, auth helpers, zod schemas), `src/hooks`, `src/types`.
- All API calls go through a single typed client in `src/lib/api.ts` using `NEXT_PUBLIC_API_BASE_URL` (value `/api/v1`, because nginx proxies `/api`). No hardcoded hosts.
- Auth: store JWT in an httpOnly cookie set by a Next.js route handler/BFF or, if simpler, a documented alternative. Route protection via `middleware.ts`; admin routes (`/admin/*`) require role `admin`.
- Forms: react-hook-form + zod. Show loading, empty and error states on every data view.
- Build for production with `output: "standalone"` and run with pm2 via `ecosystem.config.js` (single instance fork mode is fine; port 3000, host 127.0.0.1).
- Accessibility basics: labels, focus states, semantic headings.
