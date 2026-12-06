# Сервис сокращения URL

Был реализован HTTP-сервис для сокращения ссылок с хранением данных в памяти процесса и определением пользователя по подписанной cookie.

## Структура проекта

```text
shortener/
  cmd/
    shortener/
      main.go
  internal/
    app/
      app.go
      app_test.go
    auth/
      cookie.go
      cookie_test.go
    storage/
      memory.go
  go.mod
  README.md
```

## Запуск

Из корня проекта (`shortener`):

```bash
go run ./cmd/shortener
```

Сервер запускается на адресе `http://localhost:8080`.

## Тестирование

Из корня проекта (`shortener`):

```bash
go test ./...
```

## Примеры запросов

### Создание короткой ссылки

```bash
curl -i -c cookies.txt -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/some/long/path"}'
```

Пример ответа:

```json
{
  "result": "http://localhost:8080/a1b2c3d4"
}
```

### Переход по короткой ссылке

```bash
curl -i http://localhost:8080/a1b2c3d4
```

При наличии ссылки возвращается статус `307 Temporary Redirect` с заголовком `Location`. Если идентификатор не найден, возвращается `404 Not Found`.

### Получение всех ссылок пользователя

```bash
curl -i -b cookies.txt http://localhost:8080/api/user/urls
```

Пример ответа:

```json
[
  {
    "short_url": "http://localhost:8080/a1b2c3d4",
    "original_url": "https://example.com/some/long/path"
  }
]
```

Если у пользователя нет сохраненных ссылок, возвращается `204 No Content`. Если cookie присутствует в запросе, но не содержит идентификатора пользователя, возвращается `401 Unauthorized`.
