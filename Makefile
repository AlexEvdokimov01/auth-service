include .env
export

export PROJECT_ROOT=${shell pwd}

env-up:
	@docker compose up -d auth-postgres

env-down:
	@docker compose down auth-postgres

env-cleanup:
	@read -p "Очистить все volume файлы окружения? База данных будет удалена, опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker volume rm auth-service_pgdata && \
		echo "Файлы окружения очещены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

env-port-forward:
	@docker compose up -d port-forwarder

env-port-forward-stop:
	@docker compose down port-forwarder

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm auth-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm auth-postgres-migrate \
		-path /migrations \
		-database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@auth-postgres:5432/$(POSTGRES_DB)?sslmode=disable" \
		"$(action)"	

logs-cleanup:
	@read -p "Очистить все log файлы? Опасность утери log файлов. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Файлы логов очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi
	
auth-run:
	@export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/main.go

auth-deploy:
	@docker compose up -d --build auth-service

auth-undeploy:
	@docker compose down auth-service

ps:
	@docker compose ps