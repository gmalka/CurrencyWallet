.DEFAULT_GOAL := up

COMPOSE ?= docker compose

.PHONY: help up down rm restart build test ps logs config

help:
	@echo "make up       Собрать и запустить проект с миграциями"
	@echo "make down     Удалить контейнеры, сохранив именованные тома"
	@echo "make rm       Удалить контейнеры, образы и тома проекта со всеми данными"
	@echo "make restart  Перезапустить проект через down и up"
	@echo "make build    Собрать образы всех приложений или одного (SERVICE=gw-exchanger)"
	@echo "make test     Запустить тесты всех сервисов"
	@echo "make ps       Показать все контейнеры, включая миграции"
	@echo "make logs     Следить за логами всех сервисов или одного (SERVICE=gw-exchanger)"
	@echo "make config   Проверить конфигурацию Compose"

up:
	$(COMPOSE) up -d --build --wait

down:
	$(COMPOSE) down

rm:
	$(COMPOSE) down --volumes --rmi all --remove-orphans

restart: down
	$(MAKE) up

build:
	$(COMPOSE) build $(SERVICE)

test:
	go test -count=1 ./gw-currency-wallet/... ./gw-exchanger/... ./gw-notification/... ./gw-analytics/...

ps:
	$(COMPOSE) ps -a

logs:
	$(COMPOSE) logs --tail=100 -f $(SERVICE)

config:
	$(COMPOSE) config -q
