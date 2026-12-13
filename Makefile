# ============================
# Configuração do Makefile para o projeto batch-upload
# Por: Abraão V. S. Santos
# ============================

.DEFAULT-GOAL := help
.PHONY: help start-dev start-db remove-db


COMPOSE_DIR := composes
COMPOSE_FILE := infra/$(COMPOSE_DIR)/docker-compose-dev.yml
ENV_FILE := ./.env
PROJECT_NAME := batch-upload-database

help:
	@echo ""
	@echo "Comandos disponíveis:"
	@echo "  start-dev     - Iniciar o servidor de desenvolvimento"
	@echo "  start-db      - Iniciar o banco de dados"
	@echo "  remove-db     - Remover o banco de dados"
	@echo ""

start-dev:
	@echo "Iniciando servidor de desenvolvimento."
	@go run ./cmd/main.go

start-db:
	@echo "Iniciando banco de dados"
	docker compose -p $(PROJECT_NAME) --env-file $(ENV_FILE) -f $(COMPOSE_FILE) up -d

remove-db:
	@echo "Removendo banco de dados"
	docker compose -p $(PROJECT_NAME) --env-file $(ENV_FILE) -f $(COMPOSE_FILE) down
