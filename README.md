# Go Course

Репозиторий с лабораторными работами по языку **Go**. Каждая работа расположена в отдельной директории `labN/` и содержит собственный `README.md` с подробным описанием задач.

## Содержание

- [Требования](#требования)
- [Структура проекта](#структура-проекта)
- [Лабораторные работы](#лабораторные-работы)
- [Запуск, сборка и тестирование](#запуск-сборка-и-тестирование)
- [Полезные команды и соглашения](#полезные-команды-и-соглашения)

## Требования

- [Go](https://go.dev/dl/) **1.21+** (актуальная стабильная ветка — 1.27)
- Любой редактор или IDE (VS Code, GoLand и т.п.)

Проверить установленную версию:
```bash
go version
```

## Структура проекта

```text
go-course/
├── lab1/      # основы языка (part1..part3/main.go)
├── lab2/      # основы языка (part1..part2/main.go)
├── lab3/      # модули и пакеты (part1/mathutils, part2/stringutils, part3, part4)
├── lab4/      # базовые конструкции (part1..part5/main.go)
├── lab5/      # структуры и интерфейсы (person, shape, stringer)
├── lab6/      # горутины (part1..part5/main.go)
├── lab7/      # сетевые серверы (TCP, WebSocket, HTTP) и клиент
├── lab8/      # REST API (handler, service, repository, middleware, validator)
├── lab9/      # сетевой клиент и мультиклиент
├── lab10/     # криптография и безопасность (task1..task6)
└── README.md
```

### Организация модулей (`go.mod`)
- **С собственным `go.mod`:** `lab3/part1`, `lab3/part2`, `lab5`, `lab7`, `lab8`, `lab9`, `lab10`.
- **Без `go.mod` (одиночные файлы):** `lab1`, `lab2`, `lab4`, `lab6`, а также `lab3/part3` и `lab3/part4`.

## Лабораторные работы

| № | Тема | Ключевые директории и файлы | Модуль |
|---|---|---|---|
| [lab1](lab1/README.md) | Основы языка | `part1..part3/main.go` | Нет |
| [lab2](lab2/README.md) | Основы языка | `part1..part2/main.go` | Нет |
| [lab3](lab3/README.md) | Модули и пакеты | `part1/mathutils`, `part2/stringutils`, `part3`, `part4` | В `part1`, `part2` |
| [lab4](lab4/README.md) | Базовые конструкции | `part1..part5/main.go` | Нет |
| [lab5](lab5/README.md) | Структуры и интерфейсы | `person/`, `shape/`, `stringer/` | Да |
| [lab6](lab6/README.md) | Горутины | `part1..part5/main.go` | Нет |
| [lab7](lab7/README.md) | Сетевые серверы | `tcp_server`, `tcp_client`, `ws_server`, `http_server` | Да |
| [lab8](lab8/README.md) | REST API | `internal/{handler,service,repository,middleware,validator}` | Да |
| [lab9](lab9/README.md) | Сетевой клиент | `cmd/client`, `cmd/multiclient`, `internal/client` | Да |
| [lab10](lab10/README.md) | Криптография и безопасность | `task1` (хэши), `task2` (шифры), `task3` (подписи), `task4` (TLS), `task5` (JWT), `task6` (сессии/CSRF) | Да |

## Запуск, сборка и тестирование

### 1. Запуск программ

**Работы без `go.mod`** (`lab1`, `lab2`, `lab4`, `lab6`, `lab3/part3`, `lab3/part4`):
```bash
cd lab1/part1
go run main.go
```

**Работы с `go.mod` в корне** (`lab5`, `lab7`, `lab8`, `lab10`):
```bash
cd lab8
go run .
```

**Работы с точкой входа в `cmd/`** (`lab9`):
```bash
cd lab9
go run ./cmd/client
```

**Модули внутри частей** (`lab3`):
```bash
cd lab3/part1
go run .
```

### 2. Сборка бинарного файла
Из директории с точкой входа (`main.go`):
```bash
go build -o app .
./app
```

### 3. Запуск тестов
Из директории с `go.mod` (тесты есть в `lab8`, `lab9`, `lab10`):
```bash
cd lab10
go test ./...
```

## Полезные команды и соглашения

### Основные команды Go

| Команда | Назначение |
|---|---|
| `go fmt ./...` | Форматирование исходного кода по стандарту Go |
| `go vet ./...` | Статический анализ кода на наличие ошибок |
| `go mod tidy` | Очистка неиспользуемых и загрузка недостающих зависимостей |
| `go test ./...` | Запуск всех тестов в текущем модуле |

### Правила оформления репозитория
- **Код:** перед коммитом код должен проходить `go fmt` и `go vet` без предупреждений.
- **Структура:** каждое подзадание располагается в отдельной подпапке; внутренние пакеты в `lab8`–`lab10` выносятся в `internal/`.
- **Коммиты:** используйте осмысленные сообщения с префиксом лабораторной (например: `lab8: add user handler test`).
