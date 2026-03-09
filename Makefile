.PHONY: up
up: ## Build and start the containers and run database migrations
	docker compose up --build -d
	docker compose run --rm migrate up

.PHONY: down
down: ## Stop and remove the containers
	docker compose down

.PHONY: restart
restart: ## Restart all containers
	$(MAKE) down
	$(MAKE) up

.PHONY: restart-frontend
restart-frontend: ## Restart the frontend container only
	docker compose up --build -d --force-recreate frontend

.PHONY: restart-backend
restart-backend: ## Restart the backend container only
	docker compose up --build -d --force-recreate backend

.PHONY: backend-logs
backend-logs: ## Show logs from the backend container only
	docker compose logs -f backend
