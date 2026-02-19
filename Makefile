.PHONY: run-backend run-frontend db-up db-down

run-backend:
	cd backend && go run cmd/api/main.go

run-frontend:
	cd frontend && npm run dev

db-up:
	docker-compose up -d mysql redis

db-down:
	docker-compose down

build-backend:
	cd backend && go build -o bin/api cmd/api/main.go
