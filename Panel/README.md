# GoHeadless CMS — Admin Panel

SvelteKit 2 admin panel configured for **SSR** with **Bun** (`svelte-adapter-bun`).

## Prerequisites

- [Bun](https://bun.sh/) 1.x

## Developing

Install dependencies and start the Vite development server (proxies `/api` and `/uploads` to `http://localhost:3030`):

```sh
bun install
bun dev
```

## Building for Production (SSR)

Build the standalone Bun SSR server into `build/`:

```sh
bun run build
```

This runs `bun --bun vite build` using `svelte-adapter-bun`.

### Running the built SSR server standalone

```sh
HOST=127.0.0.1 PORT=3001 bun build/index.js
```

In Docker and production, the root Go server automatically spawns and manages `web/index.js` on `127.0.0.1:${SSR_PORT}` and proxies non-API requests to it. See [../DOCKER-README.md](../DOCKER-README.md) for details.

> Note: This project uses `svelte-adapter-bun` for compatibility with SvelteKit 2 (`@sveltejs/kit@^2.50.2`). Upgrading to `@sveltejs/adapter-bun` requires migrating to SvelteKit 3.
