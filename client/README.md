# RentSync client

The client is a React application built with Vite. Its current screen is a
static dashboard shell intended as a starting point; it does not fetch or
persist data.

## Structure

```text
src/
  app/                 Application composition and app-level styles
  components/layout/   Shared navigation and shell components
  features/            Feature-owned screens and components
  shared/styles/       Design tokens and global styles
  main.jsx             Browser entry point
```

Keep feature-specific UI with its feature. Put reusable, domain-neutral pieces
in `components/` or `shared/`; keep network clients and feature behavior out of
the presentation scaffold until they are needed.

## Commands

Run these from `client/`:

```sh
npm run dev
npm run lint
npm run build
npm run preview
```
