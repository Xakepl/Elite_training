# Practice 09 — Gin API

## Описание

Практика по созданию HTTP API на Go с использованием Gin.

Реализован REST API для управления задачами с обработкой HTTP-запросов, валидацией входных данных и обработкой ошибок.

## Реализованные возможности

- Получение списка задач.
- Фильтрация задач по статусу.
- Получение задачи по ID.
- Создание новой задачи.
- Проверка корректности входных JSON-данных.
- Валидация ID, названия и приоритета задачи.
- Обработка некорректных запросов и отсутствующих задач.

## API

Базовый адрес: `http://localhost:8080/api/v1`

| Метод | Endpoint | Описание |
| :--- | :--- | :--- |
| GET | `/tasks` | Получение списка задач |
| GET | `/tasks/:id` | Получение задачи по ID |
| POST | `/tasks` | Создание задачи |

Для фильтрации списка используется query-параметр `status`.

### Примеры запросов

Получение списка задач:

```bash
curl http://localhost:8080/api/v1/tasks
```

![тест](tasks.png)



Создание задачи:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Gin","priority":2}'
```

При успешном создании возвращается HTTP `201 Created`.

```bash
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Date: Thu, 24 Dec 2026 19:26:16 GMT
Content-Length: 65
```

## Запуск

Из корневой директории проекта:

```bash
go run ./cmd/task-gin
```

```bash
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
 - using env:   export GIN_MODE=release
 - using code:  gin.SetMode(gin.ReleaseMode)

[GIN-debug] GET    /health                   --> main.baseRouter.func3 (2 handlers)
[GIN-debug] GET    /api/v1/tasks             --> main.listTasks.func1 (2 handlers)
[GIN-debug] GET    /api/v1/tasks/:id         --> main.getTask.func1 (2 handlers)
[GIN-debug] POST   /api/v1/tasks             --> main.createTask.func1 (2 handlers)
2026/12/24 22:25:45 http://127.0.0.1:8080
decode error: <nil>

```

## Проверка

```bash
go test ./cmd/task-gin
go test -race ./cmd/task-gin
go vet ./cmd/task-gin
```

```bash
ok      example.com/go-practice-01/cmd/task-gin (cached)
ok      example.com/go-practice-01/cmd/task-gin (cached)
```

Все три проверки выполнены успешно.

## Используемые технологии

- Go
- Gin Framework
- HTTP / REST API
- JSON
  CHAT GPT (для оформления readme)