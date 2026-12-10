# RentSync client

The client is a React application built with Vite. Login, registration, email
verification, password recovery, and the dashboard session guard use the
versioned backend API. The browser only holds the CSRF token in memory; session
authentication is handled by the backend's HttpOnly cookie.

## Structure

```text
src/
  app/                 Application composition and app-level styles
  components/layout/   Shared navigation and shell components
  features/auth/       Login, registration, verification, and recovery pages
  features/dashboard/  Authenticated dashboard shell
  shared/api/          Same-origin API helpers
  shared/styles/       Design tokens and global styles
  main.jsx             Browser entry point
```

Keep feature-specific UI with its feature. Put reusable, domain-neutral pieces
in `components/` or `shared/`; keep network clients and feature behavior out of
the presentation scaffold until they are needed.

## Commands

Run the API from `server/` and Vite from `client/`. Vite proxies `/api` to
`http://127.0.0.1:8080` by default; configure `VITE_API_PROXY_TARGET` to use a
different local API address. In production, configure the static host to serve
`index.html` for `/login`, `/register`, `/verify-email`, and `/reset-password`.

Run these commands from `client/`:

```sh
npm run dev
npm run lint
npm run build
npm run preview
```
