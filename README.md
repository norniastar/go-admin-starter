# go-admin-starter

Modern admin starter built with React, shadcn/ui, TypeScript, and GoFrame.

## Local Development

```bash
docker compose up mysql redis
cd server && go run .
cd web && pnpm dev
```

Default account:

- Username: `admin`
- Password: `123456`

## Service Ports

- Web: http://127.0.0.1:5173
- API: http://127.0.0.1:8000
- MySQL: 127.0.0.1:3306
- Redis: 127.0.0.1:6379

## Validation

```bash
./scripts/dev-check.sh
```

The script starts MySQL and Redis, runs backend tests, runs frontend tests and build, then performs authenticated API smoke checks against the local server.

Manual UI smoke checks:

- http://127.0.0.1:5173 loads the login page.
- `admin / 123456` logs in and loads `/dashboard`.
- Sidebar menus come from `/api/v1/base/menus`.
- Preference controls persist after refresh.
- Logout returns to `/login` and invalidates the current token.
