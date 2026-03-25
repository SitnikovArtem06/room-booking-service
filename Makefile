COMPOSE ?= docker compose

.PHONY: up seed

up:
	$(COMPOSE) up -d --build

seed:
	$(COMPOSE) exec -T db psql -v ON_ERROR_STOP=1 -U $$POSTGRES_USER -d $$POSTGRES_DB < scripts/seed.sql
