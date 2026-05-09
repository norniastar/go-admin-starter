.PHONY: dev docker-up docker-down server-test web-test test server-run web-dev gen-dao

dev:
	docker compose up mysql redis

docker-up:
	docker compose up --build

docker-down:
	docker compose down

server-run:
	cd server && go run .

web-dev:
	cd web && pnpm dev --host 127.0.0.1

server-test:
	cd server && go test ./...

web-test:
	cd web && pnpm test

test: server-test web-test

gen-dao:
	cd server && gf gen dao
