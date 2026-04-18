include .env

.PHONY: test
test:
	@go test -v ./...


.PHONY: clear-cache
clear-cache:
	@go clean -cache -testcache -modcache


.PHONY: start-docker
start-docker:
	@docker compose up -d

.PHONY: stop-docker
stop-docker:
	@docker compose down

.PHONY: restart-docker
restart-docker:
	@docker compose down
	@docker compose up -d


.PHONY: clear-docker
clear-docker:
	@docker compose down
	@docker system prune -a
	@docker volume prune
	@docker network prune
	@docker system prune -a --volumes
	@docker system prune -a --volumes


.PHONY: seedDatabase
seedDatabase:
	@go run ./cmd/seed