#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NODE22_BIN="/Users/nornia/.nvm/versions/node/v22.21.1/bin"

if [ -d "$NODE22_BIN" ]; then
  export PATH="$NODE22_BIN:$PATH"
fi

export COREPACK_HOME="$ROOT_DIR/web/.corepack"
export NO_PROXY="127.0.0.1,localhost,::1,${NO_PROXY:-}"
export no_proxy="127.0.0.1,localhost,::1,${no_proxy:-}"
DEV_CONFIG="/tmp/go-admin-dev-check.yaml"
MYSQL_PORT="3306"
REDIS_PORT="6379"
TEMP_CONTAINERS=()

cleanup() {
  if [ -n "${SERVER_PID:-}" ]; then
    kill "$SERVER_PID" 2>/dev/null || true
  fi
  if [ "${#TEMP_CONTAINERS[@]}" -gt 0 ]; then
    docker rm -f "${TEMP_CONTAINERS[@]}" >/dev/null 2>&1 || true
  fi
  rm -f "$DEV_CONFIG"
}

trap cleanup EXIT

if nc -z 127.0.0.1 3306 || nc -z 127.0.0.1 6379; then
  echo "start isolated mysql and redis on 13306/16379"
  MYSQL_PORT="13306"
  REDIS_PORT="16379"
  docker rm -f go-admin-devcheck-mysql go-admin-devcheck-redis >/dev/null 2>&1 || true
  docker run -d --name go-admin-devcheck-mysql \
    -e MYSQL_ROOT_PASSWORD=root \
    -e MYSQL_DATABASE=go_admin \
    -e MYSQL_USER=go_admin \
    -e MYSQL_PASSWORD=go_admin \
    -p 127.0.0.1:${MYSQL_PORT}:3306 \
    -v "$ROOT_DIR/hack/sql:/docker-entrypoint-initdb.d:ro" \
    mysql:8.4 \
    --character-set-server=utf8mb4 \
    --collation-server=utf8mb4_unicode_ci >/dev/null
  docker run -d --name go-admin-devcheck-redis -p 127.0.0.1:${REDIS_PORT}:6379 redis:7 >/dev/null
  TEMP_CONTAINERS=(go-admin-devcheck-mysql go-admin-devcheck-redis)
else
  docker compose up -d mysql redis
fi

cat > "$DEV_CONFIG" <<YAML
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

database:
  default:
    link: "mysql:go_admin:go_admin@tcp(127.0.0.1:${MYSQL_PORT})/go_admin?loc=Local&parseTime=true"
    debug: true

redis:
  default:
    address: "127.0.0.1:${REDIS_PORT}"
    db: 0
    pass: ""

jwt:
  secret: "dev-check-secret"
  expires: "24h"

upload:
  mode: "local"
  localPath: "./resource/upload"
  staticPrefix: "/static/upload"
  maxSize: 10485760
YAML

for _ in {1..60}; do
  if nc -z 127.0.0.1 "$MYSQL_PORT" && nc -z 127.0.0.1 "$REDIS_PORT"; then
    break
  fi
  sleep 1
done

echo "backend tests"
(cd "$ROOT_DIR/server" && go test ./...)

echo "frontend tests"
(cd "$ROOT_DIR/web" && pnpm test && pnpm build)

echo "start backend"
(cd "$ROOT_DIR/server" && go run . --gf.gcfg.path=/tmp --gf.gcfg.file=go-admin-dev-check.yaml) &
SERVER_PID=$!

for _ in {1..30}; do
  if curl -fsS --max-time 3 http://127.0.0.1:8000/ >/dev/null; then
    break
  fi
  sleep 1
done

echo "login smoke"
TOKEN="$(
  curl -s --max-time 10 -X POST http://127.0.0.1:8000/api/v1/base/login \
    -H 'Content-Type: application/json' \
    -d '{"username":"admin","password":"123456"}' | jq -r '.data.accessToken'
)"

test "$TOKEN" != "null"
test -n "$TOKEN"

curl -s --max-time 10 http://127.0.0.1:8000/api/v1/base/user-info \
  -H "Authorization: Bearer $TOKEN" | jq -e '.code == 0'

curl -s --max-time 10 http://127.0.0.1:8000/api/v1/base/menus \
  -H "Authorization: Bearer $TOKEN" | jq -e '.code == 0'
