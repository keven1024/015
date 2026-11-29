# 015 Frontend

The frontend is part of the 015 pnpm workspace and uses Nuxt 4. For setup, configuration, and development commands, see the [project README](../README.md) or [中文说明](../README-zh.md).

The development server defaults to `http://localhost:5000` and proxies `/api` requests to `http://127.0.0.1:5001` by default.

`GET /healthz` checks that the frontend server is running. `GET /api/healthz` checks that the backend server is running through the API proxy; the backend also exposes `GET /healthz` directly. Both return HTTP 200 and `ok` without checking external dependencies.
