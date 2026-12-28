# Currency Wallet

Учебный проект на Go. При регистрации пользователь получает кошельки в USD, RUB и EUR. Деньги можно вносить, снимать и обменивать между кошельками. Сервис кошелька запрашивает курсы по gRPC и публикует события операций в Kafka.

## Сервисы

| Сервис | Назначение | Как обратиться |
| --- | --- | --- |
| [gw-currency-wallet](gw-currency-wallet/) | Регистрирует пользователей, выдаёт токены и проводит операции. Хранит балансы и сессии в PostgreSQL, кеширует курсы в Redis на 30 секунд. | HTTP на `localhost:8080` · [Swagger UI](http://localhost:8080/swagger/index.html) |
| [gw-exchanger](gw-exchanger/) | Читает курсы валют из собственной базы PostgreSQL. | gRPC на `gw-exchanger:50051` внутри сети Compose |
| [gw-notification](gw-notification/) | Сохраняет крупные успешные операции в MongoDB. | Читает топик Kafka `wallet-events`. HTTP API нет. |
| [gw-analytics](gw-analytics/) | Сохраняет события из `wallet-events` в ClickHouse и рассчитывает статистику по периодам. | HTTP на `localhost:8081` |

## Запуск

Для запуска нужны Docker и Docker Compose. В корне проекта выполните `make`.

```bash
make
```

Без Make выполните `docker compose up -d --build --wait`. Compose собирает приложения и применяет миграции обеих баз PostgreSQL и ClickHouse. В выводе `make ps` статус `Exited (0)` у контейнеров `*-migrate` означает успешное завершение.

Для контейнеров используются файлы `docker.env` каждого сервиса и [kafka.env](kafka.env). Файлы `config.env` предназначены для запуска приложений вне Docker. Порты HTTP можно изменить через `WALLET_PORT` и `ANALYTICS_PORT`.

| Команда | Действие |
| --- | --- |
| `make ps` | Показать состояние контейнеров |
| `make logs SERVICE=gw-currency-wallet` | Следить за логами кошелька. Без `SERVICE` видны все сервисы |
| `make restart` | Перезапустить проект с пересборкой |
| `make down` | Остановить проект и сохранить данные в именованных томах |
| `make rm` | **Удалить контейнеры, образы и тома проекта вместе с данными** |

## Кошелёк

Примеры можно импортировать в Postman по одному. В терминале замените `{{token}}` и `{{refresh_token}}` значениями из ответа на вход.

### Проверка доступности

```bash
curl --request GET 'http://localhost:8080/ready'
```

### Регистрация и вход

Для нового пользователя используйте уникальные имя и адрес электронной почты.

```bash
curl --request POST 'http://localhost:8080/api/v1/register' \
  --header 'Content-Type: application/json' \
  --data-raw '{"username":"alice","email":"alice@example.com","password":"example-password"}'
```

```bash
curl --request POST 'http://localhost:8080/api/v1/login' \
  --header 'Content-Type: application/json' \
  --data-raw '{"username":"alice","password":"example-password"}'
```

Сохраните запросы в одной коллекции Postman. Скопируйте поля ответа `token` и `refresh_token` в одноимённые переменные коллекции. По умолчанию токен доступа действует 15 минут. В Swagger UI нажмите **Authorize** и введите `Bearer` и значение `token` через пробел.

### Пополнение и снятие

Передавайте положительную сумму и код валюты из трёх заглавных латинских букв. При пополнении кошелёк округляет сумму вниз до двух знаков после запятой, при снятии — вверх.

```bash
curl --request POST 'http://localhost:8080/api/v1/wallet/deposit' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data-raw '{"currency":"RUB","amount":30000}'
```

```bash
curl --request POST 'http://localhost:8080/api/v1/wallet/withdraw' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data-raw '{"currency":"RUB","amount":1000}'
```

### Курсы и обмен

```bash
curl --request GET 'http://localhost:8080/api/v1/exchange/rates' \
  --header 'Authorization: Bearer {{token}}'
```

Курс показывает, сколько единиц валюты дают за 1 USD. При начальных курсах 1 USD стоит 90 RUB или 0,85 EUR. Поэтому за 9 000 RUB пользователь получит 85 EUR.

```bash
curl --request POST 'http://localhost:8080/api/v1/exchange' \
  --header 'Authorization: Bearer {{token}}' \
  --header 'Content-Type: application/json' \
  --data-raw '{"from_currency":"RUB","to_currency":"EUR","amount":9000}'
```

### Баланс

```bash
curl --request GET 'http://localhost:8080/api/v1/balance' \
  --header 'Authorization: Bearer {{token}}'
```

При начальных курсах после трёх операций у нового пользователя останется 20 000 RUB и 85 EUR.

```json
{"balance":{"RUB":20000,"EUR":85,"USD":0}}
```

Для `/ready`, `/api/v1/balance` и `/api/v1/exchange/rates` также доступен метод `HEAD`.

### Обновление токенов

```bash
curl --request POST 'http://localhost:8080/api/v1/refresh' \
  --header 'Content-Type: application/json' \
  --data-raw '{"refresh_token":"{{refresh_token}}"}'
```

После успешного запроса сохраните оба новых значения. Старый refresh-токен больше не действует.

## Курсы по gRPC

Кошелёк вызывает `exchange.ExchangeService/GetExchangeRates` с пустым сообщением `{}`. Метод возвращает все курсы в поле `rates`. Контракт описан в [exchange.proto](gw-exchanger/internal/exchangepb/exchange.proto). Порт gRPC доступен только внутри сети Compose. С хоста курсы можно получить через HTTP API кошелька.

## Крупные операции

`gw-notification` сохраняет события со статусом `success` и суммой от `MIN_AMOUNT` включительно. По умолчанию порог равен 30 000 в исходной валюте операции. Из примеров выше в MongoDB попадёт только пополнение. Последнюю запись можно посмотреть из корня проекта.

```bash
docker compose exec mongo mongosh --quiet gw_notification --eval 'db.operations.find().sort({created_at:-1}).limit(1).toArray()'
```

## Аналитика

Статистика охватывает всех пользователей. Токен не требуется. События поступают через Kafka, поэтому последние операции могут появиться с небольшой задержкой.

```bash
curl --request GET 'http://localhost:8081/api/v1/analytics?from=2025-01-01T00:00:00Z&to=2030-01-01T00:00:00Z&interval=5m'
```

- `from` и `to` задают диапазон в формате RFC 3339. Начало включается, конец исключается.
- `interval` задаёт размер периода. Допустимы `1m`, `5m`, `1h`, `1d` и `1w`.
- В `periods` возвращаются только периоды с событиями. Для каждого периода доступны число успешных и неуспешных операций по типам, средняя задержка в миллисекундах, доля ошибок, доля операций с повторами и общее число повторов.
