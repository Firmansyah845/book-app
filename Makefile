run:
	@go run ./cmd/api server

migrate:
	@go run ./cmd/api migrate

seed:
	@go run ./cmd/api seed

migrate-seed:
	@go run ./cmd/api migrate-seed

build:
	@CGO_ENABLED=0 go build -ldflags="-w -s -X main.Version=$(shell git describe --tags --always 2>/dev/null || echo dev) -X main.BuildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)" -o ./tmp/server ./cmd/api

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down -v

docker-logs:
	docker-compose logs -f api

test:
	@go test -v -cover ./...

tidy:
	@go mod tidy

run-linter:
	rm -f report.html
	golangci-lint run ./...

clean:
	rm -rf tmp/