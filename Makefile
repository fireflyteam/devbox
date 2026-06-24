.PHONY: up down build logs backend-shell frontend-shell test

up:
	docker compose up -d

build:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

backend-shell:
	docker compose exec backend sh

frontend-shell:
	docker compose exec frontend sh

test:
	cd backend && go test ./...
