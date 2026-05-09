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
