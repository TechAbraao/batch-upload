# ============================
# Configuração do Makefile para o projeto batch-upload
# Por: Abraão V. S. Santos
# ============================

.DEFAULT_GOAL := help
.PHONY: help test start-dev start-db stop-db remove-db reset-db logs-db psql

ifneq (,$(wildcard ./.env))
    include .env
    export
endif

COMPOSE_DIR  := composes
COMPOSE_FILE := infra/$(COMPOSE_DIR)/docker-compose-dev.yml
ENV_FILE     := ./.env
PROJECT_NAME := batch-upload-database

COMPOSE := docker compose -p $(PROJECT_NAME) --env-file $(ENV_FILE) -f $(COMPOSE_FILE)

help:
	@echo ""
	@echo "Comandos disponíveis:"
	@echo "  test        - Executar os testes"
	@echo "  start-dev   - Iniciar o servidor de desenvolvimento"
	@echo "  start-db    - Iniciar o banco de dados"
	@echo "  stop-db     - Parar o banco (mantém os dados)"
	@echo "  remove-db   - Remover container e VOLUMES (apaga os dados)"
	@echo "  reset-db    - Apagar tudo e subir um banco limpo"
	@echo "  logs-db     - Ver logs do banco"
	@echo "  psql        - Abrir o psql dentro do container"
	@echo ""

test:
	@go test ./...

start-dev:
	@echo "Iniciando servidor de desenvolvimento."
	@go run ./cmd/main.go

start-db:
	@echo "Iniciando banco de dados"
	$(COMPOSE) up -d

stop-db:
	@echo "Parando banco de dados (dados preservados)"
	$(COMPOSE) stop

remove-db:
	@echo "Removendo banco de dados, containers e volumes"
	$(COMPOSE) down -v --remove-orphans

reset-db: remove-db start-db
	@echo "Banco recriado do zero"

logs-db:
	$(COMPOSE) logs -f

psql:
	$(COMPOSE) exec postgres psql -U "$(POSTGRES_USER)" -d "$(POSTGRES_DB)"
