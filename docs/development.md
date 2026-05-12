# Development Guide

## Required Tools

- Go 1.25 or newer
- Docker and Docker Compose
- Node 22
- pnpm 10
- jq for smoke checks

## Startup

```bash
docker compose up -d mysql redis
cd server && go run .
cd web && pnpm install && pnpm dev
```

Backend runs on http://127.0.0.1:8000. Frontend runs on http://127.0.0.1:5173.

## Database And DAO

Schema and seed SQL live under `server/hack`. After schema changes, regenerate DAO/model files with the GoFrame generator from the server module.

## Tests

```bash
cd server && go test ./...
cd web && pnpm test && pnpm build
./scripts/dev-check.sh
```

## Troubleshooting

- If frontend dependency installation fails, verify Node 22 is first in PATH and Corepack can download pnpm.
- If login returns `40100`, check Redis connectivity and token whitelist keys.
- If protected APIs return forbidden errors, inspect Casbin policies for the current authority.
- If uploaded files are inaccessible, verify `server/resource/upload` exists and `/static/upload` is served.

