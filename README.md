# Currency Wallet

## Сервисы

| Сервис | Назначение | Технологии |
| --- | --- | --- |
| [gw-currency-wallet](gw-currency-wallet/) | Регистрация, авторизация, управление балансом и обмен валют | Go, REST, JWT, PostgreSQL, Redis, gRPC, Kafka |
| [gw-exchanger](gw-exchanger/) | Выдача курсов валют относительно USD | Go, gRPC, Protobuf, PostgreSQL |
| [gw-notification](gw-notification/) | Отбор и хранение успешных операций от 30 000 единиц исходной валюты | Go, Kafka, MongoDB |
| [gw-analytics](gw-analytics/) | Агрегация операций, ошибок, повторных попыток и задержек по периодам | Go, REST, Kafka, ClickHouse |

## Управление проектом

| Команда | Действие |
| --- | --- |
| `make` | Сборка, миграции и запуск через Docker Compose |
| `make test` | Запуск тестов всех сервисов |
| `make ps` | Статус контейнеров |
| `make logs` | Логи всех сервисов |
| `make restart` | Перезапуск с пересборкой |
| `make down` | Остановка с сохранением томов |
| `make rm` | **Удаление контейнеров, образов и томов с данными** |

## gw-currency-wallet

REST API для регистрации, авторизации и операций с кошельками. Балансы и сессии хранятся в PostgreSQL. События пополнения, снятия и обмена публикуются в Kafka.

[Swagger UI](http://localhost:8080/swagger/index.html) · [Спецификация API](gw-currency-wallet/docs/swagger.yaml)

**Регистрация**

```bash
curl --request POST 'http://localhost:8080/api/v1/register' \
  --header 'Content-Type: application/json' \
  --data-raw '{"username":"alice","email":"alice@example.com","password":"example-password"}'
```

**Вход** — в следующих запросах `{{token}}` обозначает значение поля `token` из ответа.

```bash
curl --request POST 'http://localhost:8080/api/v1/login' \
  --header 'Content-Type: application/json' \
  --data-raw '{"username":"alice","password":"example-password"}'
```

**Пополнение на 30 000 RUB**

```bash
curl --request POST 'http://localhost:8080/api/v1/wallet/deposit' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data-raw '{"currency":"RUB","amount":30000}'
```

**Обмен 9 000 RUB на EUR**

```bash
curl --request POST 'http://localhost:8080/api/v1/exchange' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data-raw '{"from_currency":"RUB","to_currency":"EUR","amount":9000}'
```

**Баланс по валютам**

```bash
curl --request GET 'http://localhost:8080/api/v1/balance' \
  --header 'Authorization: Bearer {{token}}'
```

## gw-exchanger

Возвращает курсы валют относительно USD через gRPC-метод [ExchangeService.GetExchangeRates](gw-exchanger/internal/exchangepb/exchange.proto). Кошелёк кеширует курсы в Redis на 30 секунд.

**Запрос курсов через API кошелька**

```bash
curl --request GET 'http://localhost:8080/api/v1/exchange/rates' \
  --header 'Authorization: Bearer {{token}}'
```

## gw-notification

Читает топик Kafka `wallet-events` и сохраняет в MongoDB успешные операции от 30 000 единиц исходной валюты включительно. Из примеров выше под условие попадает только пополнение. HTTP API нет.

## gw-analytics

Читает события из `wallet-events` и хранит их в ClickHouse. Возвращает статистику по типам и статусам операций, среднюю задержку, долю ошибок и число повторных попыток.

**Статистика за сутки по часам**

```bash
curl --request GET 'http://localhost:8081/api/v1/analytics?from=2026-12-28T00:00:00Z&to=2026-12-29T00:00:00Z&interval=1h'
```

Диапазон — от `from` включительно до `to` без включения верхней границы (RFC 3339). Интервалы — `1m`, `5m`, `1h`, `1d`, `1w`.
