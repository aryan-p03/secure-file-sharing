.PHONY: up
up: ## Build and start the containers
	docker-compose up --build -d

.PHONY: down
down: ## Stop and remove the containers
	docker-compose down

.PHONY: restart
restart: ## Restart the containers
	$(MAKE) down
	$(MAKE) up

.PHONY: backend-logs
backend-logs: ## Show logs from the backend container only
	docker-compose logs -f backend
