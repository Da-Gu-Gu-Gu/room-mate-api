.PHONY:  run dev migrate-up migrate-down up down tidy 


run:
	go run ./cmd/server 

dev: 
	go run ./cmd/server  

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

up:
	docker compose -f docker/compose.yml up -d

down:
	docker compose -f docker/compose.yml down

tidy:
	go mod tidy

.PHONY: docs
docs:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -d cmd/server,internal -g main.go \
		--parseInternal --propertyStrategy pascalcase --markdownFiles internal/apidocs \
		--outputTypes yaml -o internal/apidocs
