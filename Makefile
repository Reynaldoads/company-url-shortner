compose-up:
	docker-compose up -d

compose-down:
	docker-compose down -v

run:
	cd server && go run ./cmd/glo.bo/main.go

restart:
	docker-compose down -v && docker-compose up --build

build:
	docker-compose build

test:
	cd server && go test ./... -v

clean:
	docker system prune --volumes