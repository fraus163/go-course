# Лабораторная работа 8: REST API для управления пользователями

Данный проект представляет собой полноценный RESTful API на Go (стандартная библиотека `net/http` с улучшенным роутингом Go 1.22+) с подключением базы данных (SQLite из коробки / PostgreSQL), централизованной обработкой ошибок, валидацией данных, пагинацией, фильтрацией и полным набором unit- и интеграционных тестов.

---

## Архитектура проекта

Кодовая база спроектирована по принципам чистой/слоистой архитектуры (Clean/Layered Architecture):

```
lab8/
├── main.go                       # Точка входа в приложение, инициализация и graceful shutdown
├── go.mod / go.sum               # Модули и зависимости
├── README.md                     # Документация API и примеры запросов
├── api_requests.http             # Файл с готовыми HTTP-запросами (для VS Code / GoLand / IntelliJ)
└── internal/
    ├── config/                   # Конфигурация приложения через переменные окружения
    │   └── config.go
    ├── handler/                  # HTTP-слой (обработчики маршрутов, ответы, статус-коды)
    │   ├── response.go           # Централизованная обработка ошибок и JSON-ответов
    │   ├── user_handler.go       # Роуты и методы для работы с пользователями
    │   └── user_handler_test.go  # Unit- и интеграционные тесты для API маршрутов
    ├── middleware/               # HTTP Middleware: логирование запросов, CORS, panic recovery
    │   └── middleware.go
    ├── model/                    # Структуры данных (User, Create/Update DTO, Pagination)
    │   └── user.go
    ├── repository/               # Слой доступа к данным (SQLRepository: SQLite / PostgreSQL)
    │   ├── repository.go         # Интерфейс репозитория
    │   └── sql_repo.go           # Реализация запросов к БД с индексами и автомиграцией
    ├── service/                  # Бизнес-логика приложения
    │   └── user_service.go
    └── validator/                # Валидация входных данных
        ├── validator.go
        └── validator_test.go     # Тесты валидации
```

---

## Запуск приложения

### 1. Запуск по умолчанию (SQLite)
По умолчанию сервер использует встроенную базу данных SQLite (`./users.db`), поэтому никаких внешних баз данных или Docker разворачивать не требуется:
```bash
go run main.go
```
Сервер запустится на порту `8080`: `http://localhost:8080`.

### 2. Запуск с PostgreSQL
Для переключения на PostgreSQL передайте переменные окружения:
```bash
# Windows PowerShell:
$env:DB_DRIVER="postgres"
$env:DB_DSN="postgres://user:password@localhost:5432/users_db?sslmode=disable"
$env:PORT="8080"
go run main.go
```

### 3. Запуск тестов
Для запуска всех тестов с подробным выводом:
```bash
go test -v ./...
```

---

## Документация API

Базовый URL: `http://localhost:8080`

Все запросы и ответы имеют формат `Content-Type: application/json; charset=utf-8`.

### Формат сущности пользователя (User)
```json
{
  "id": 1,
  "name": "Иван Иванов",
  "email": "ivan@example.com",
  "age": 25,
  "created_at": "2026-11-10T17:00:00Z",
  "updated_at": "2026-11-10T17:00:00Z"
}
```

---

### Маршруты API

#### 1. Получение списка пользователей (с пагинацией и фильтрацией)
- **Метод**: `GET`
- **Маршрут**: `/users`
- **Параметры строки запроса (Query Params)**:
  - `page` *(необязательный, int, по умолчанию `1`)*: Номер страницы.
  - `limit` *(необязательный, int, по умолчанию `10`, максимум `100`)*: Количество пользователей на странице.
  - `name` *(необязательный, string)*: Фильтр по имени (поиск по подстроке, регистронезависимый).
  - `email` *(необязательный, string)*: Фильтр по email (поиск по подстроке).
  - `age` *(необязательный, int)*: Точный возраст.
  - `min_age` *(необязательный, int)*: Минимальный возраст.
  - `max_age` *(необязательный, int)*: Максимальный возраст.

**Пример запроса**:
```http
GET /users?page=1&limit=5&min_age=18&max_age=30 HTTP/1.1
Host: localhost:8080
```

**Пример успешного ответа (`200 OK`)**:
```json
{
  "data": [
    {
      "id": 1,
      "name": "Иван Иванов",
      "email": "ivan@example.com",
      "age": 25,
      "created_at": "2026-11-10T17:00:00Z",
      "updated_at": "2026-11-10T17:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 5,
  "total_pages": 1
}
```

---

#### 2. Получение конкретного пользователя по ID
- **Метод**: `GET`
- **Маршрут**: `/users/{id}`

**Пример запроса**:
```http
GET /users/1 HTTP/1.1
Host: localhost:8080
```

**Пример ответа (`200 OK`)**:
```json
{
  "id": 1,
  "name": "Иван Иванов",
  "email": "ivan@example.com",
  "age": 25,
  "created_at": "2026-11-10T17:00:00Z",
  "updated_at": "2026-11-10T17:00:00Z"
}
```

**Пример ответа (`404 Not Found`)**:
```json
{
  "error": "Resource not found",
  "code": 404
}
```

---

#### 3. Добавление нового пользователя
- **Метод**: `POST`
- **Маршрут**: `/users`
- **Заголовки**: `Content-Type: application/json`

**Тело запроса (Body)**:
```json
{
  "name": "Алексей Смирнов",
  "email": "alexey@example.com",
  "age": 28
}
```

**Правила валидации**:
- `name`: обязательное, длина от 2 до 100 символов.
- `email`: обязательное, валидный формат электронной почты, уникальное значение.
- `age`: обязательное, целое число от 0 до 150.

**Пример успешного ответа (`201 Created`)**:
```json
{
  "id": 2,
  "name": "Алексей Смирнов",
  "email": "alexey@example.com",
  "age": 28,
  "created_at": "2026-11-10T17:05:00Z",
  "updated_at": "2026-11-10T17:05:00Z"
}
```

**Пример ошибки валидации (`422 Unprocessable Entity`)**:
```json
{
  "error": "Validation error",
  "code": 422,
  "details": {
    "email": "Email is not in a valid format",
    "name": "Name must be at least 2 characters long"
  }
}
```

**Пример конфликта email (`409 Conflict`)**:
```json
{
  "error": "Email already exists",
  "code": 409,
  "details": {
    "email": "A user with this email address already exists"
  }
}
```

---

#### 4. Обновление пользователя
- **Метод**: `PUT`
- **Маршрут**: `/users/{id}`
- **Заголовки**: `Content-Type: application/json`

**Тело запроса (Body)**:
Все поля являются опциональными, но должно быть передано хотя бы одно поле:
```json
{
  "name": "Алексей Петров",
  "age": 29
}
```

**Пример ответа (`200 OK`)**:
```json
{
  "id": 2,
  "name": "Алексей Петров",
  "email": "alexey@example.com",
  "age": 29,
  "created_at": "2026-11-10T17:05:00Z",
  "updated_at": "2026-11-10T17:10:00Z"
}
```

---

#### 5. Удаление пользователя
- **Метод**: `DELETE`
- **Маршрут**: `/users/{id}`

**Пример запроса**:
```http
DELETE /users/2 HTTP/1.1
Host: localhost:8080
```

**Пример ответа (`200 OK`)**:
```json
{
  "message": "User deleted successfully"
}
```

---

#### 6. Проверка работоспособности (Health Check)
- **Метод**: `GET`
- **Маршрут**: `/health`

**Пример ответа (`200 OK`)**:
```json
{
  "status": "UP",
  "driver": "sqlite"
}
```

---

## Формат централизованных ошибок

Все ошибки API возвращаются в едином структурированном виде:
```json
{
  "error": "Текстовое описание ошибки",
  "code": 400,
  "details": {
    "field": "Пояснение для конкретного поля"
  }
}
```

| HTTP Код | Описание |
|----------|----------|
| `200 OK` | Успешное выполнение запроса |
| `201 Created` | Пользователь успешно создан |
| `400 Bad Request` | Неверный JSON или некорректный ID в URL |
| `404 Not Found` | Пользователь с указанным ID не найден |
| `409 Conflict` | Пользователь с таким email уже существует в базе данных |
| `422 Unprocessable Entity` | Нарушение правил валидации полей |
| `500 Internal Server Error` | Внутренняя ошибка сервера (с перехватом panic) |
