# Currency Wallet

## Сервисы

| Сервис | Назначение | Технологии |
| --- | --- | --- |
| [gw-currency-wallet](gw-currency-wallet/) | Регистрация, авторизация, управление балансом и обмен валют | Go, Gin, JWT, PostgreSQL, Redis, gRPC, Kafka |
| [gw-exchanger](gw-exchanger/) | Выдача курсов валют относительно USD | Go, gRPC, Protobuf, PostgreSQL |
| [gw-notification](gw-notification/) | Отбор и хранение успешных операций от 30 000 единиц исходной валюты | Go, Kafka, MongoDB |
| [gw-analytics](gw-analytics/) | Агрегация операций, ошибок, повторных попыток и задержек по периодам | Go, Gin, Kafka, ClickHouse |

## Управление проектом

| Команда | Действие |
| --- | --- |
| `make` | Сборка, миграции и запуск через Docker Compose |
| `make ps` | Статус контейнеров |
| `make logs` | Логи всех сервисов |
| `make restart` | Перезапуск с пересборкой |
| `make down` | Остановка с сохранением томов |
| `make rm` | **Удаление контейнеров, образов и томов с данными** |

## API кошелька

`http://localhost:8080` · [Swagger UI](http://localhost:8080/swagger/index.html) · [Спецификация API](gw-currency-wallet/docs/swagger.yaml)

| Метод | Путь | Назначение | Тело запроса (JSON) |
| --- | --- | --- | --- |
| GET, HEAD | `/ready` | Проверка доступности | — |
| POST | `/api/v1/register` | Регистрация | `{"username":"alice","email":"alice@example.com","password":"example-password"}` |
| POST | `/api/v1/login` | Вход | `{"username":"alice","password":"example-password"}` |
| POST | `/api/v1/refresh` | Обновление пары токенов | `{"refresh_token":"{{refresh_token}}"}` |

### Операции с кошельком

Заголовок авторизации — `Authorization: Bearer {{token}}`.

| Метод | Путь | Назначение | Тело запроса (JSON) |
| --- | --- | --- | --- |
| GET, HEAD | `/api/v1/balance` | Баланс по валютам | — |
| POST | `/api/v1/wallet/deposit` | Пополнение | `{"currency":"RUB","amount":30000}` |
| POST | `/api/v1/wallet/withdraw` | Снятие | `{"currency":"RUB","amount":1000}` |
| GET, HEAD | `/api/v1/exchange/rates` | Курсы валют | — |
| POST | `/api/v1/exchange` | Обмен | `{"from_currency":"RUB","to_currency":"EUR","amount":9000}` |

## API аналитики

`GET http://localhost:8081/api/v1/analytics` · Без авторизации

| Параметр | Значение |
| --- | --- |
| `from` | Начало периода (RFC 3339), включается в выборку |
| `to` | Конец периода (RFC 3339), исключается из выборки |
| `interval` | `1m`, `5m`, `1h`, `1d`, `1w` |

## Взаимодействие сервисов

- **gRPC** — `gw-currency-wallet` запрашивает курсы у `gw-exchanger:50051` через [ExchangeService.GetExchangeRates](gw-exchanger/internal/exchangepb/exchange.proto).
- **Kafka** — `gw-currency-wallet` публикует события пополнения, снятия и обмена в топик `wallet-events`. Подписчики — `gw-notification` и `gw-analytics`.
