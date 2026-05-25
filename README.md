# OrgTree — API организационной структуры

REST API для управления организационной структурой компании: подразделения, сотрудники, иерархическое дерево.

## Технологии

- **Go** 1.25
- **GORM** — ORM для PostgreSQL
- **PostgreSQL** — БД
- **Docker** / **docker-compose** — контейнеризация
- **Goose** — миграции БД
- **testcontainers-go** — интеграционные тесты
- **mockery** — генерация моков

## Архитектура (Clean Architecture)

```
cmd/api/                    — точка входа
internal/
  domain/                   — сущности: Department, Employee, ошибки
  usecase/
    ports/                  — интерфейсы репозиториев
    department/             — бизнес-логика подразделений
      mocks/                — сгенерированные моки
    employee/               — бизнес-логика сотрудников
    tx_manager.go           — интерфейс TxManager
  infrastructure/
    postgres/               — реализация репозиториев (GORM), TxManager
    config/                 — конфигурация (ENV)
    logger/                 — логирование (slog)
  transport/
    http/                   — HTTP-хендлеры, роутер, DTO, response/request
```

### Принципы

- **Интерфейсы на стороне потребителя** (Dependency Inversion) — репозитории реализуют порты из `usecase/ports`
- **Бизнес-логика в usecase** — хендлеры только парсят запросы и возвращают ответы
- **Транзакции через TxManager** — согласованность данных

## Быстрый старт

```bash
docker-compose up --build
```

API доступен на `http://localhost:8080`.

## API

### Подразделения

|   Метод  |                      Путь                          | Описание                         |
|----------|----------------------------------------------------|----------------------------------|
|  `POST`  | `/departments/`                                    | Создать подразделение            |
|  `GET`   | `/departments/{id}?depth=1&include_employees=true` | Получить подразделение с деревом |
| `PATCH`  | `/departments/{id}`                                | Обновить подразделение           |
| `DELETE` | `/departments/{id}?mode=cascade\|reassign`         | Удалить подразделение            |

### Сотрудники

| Метод  |              Путь              | Описание           |
|--------|--------------------------------|--------------------|
| `POST` | `/departments/{id}/employees/` | Создать сотрудника |

### Примеры

```bash
# Создать корневое подразделение
curl -X POST http://localhost:8080/departments/ \
  -H "Content-Type: application/json" \
  -d '{"name":"IT"}'

# Создать сотрудника
curl -X POST http://localhost:8080/departments/1/employees/ \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Иван Иванов","position":"Developer"}'

# Получить дерево с глубиной 2
curl "http://localhost:8080/departments/1?depth=2&include_employees=true"

# Каскадное удаление
curl -X DELETE "http://localhost:8080/departments/1?mode=cascade"

# Переместить сотрудников и удалить
curl -X DELETE "http://localhost:8080/departments/1?mode=reassign&reassign_to_department_id=2"
```

## Тестирование

### Unit-тесты (бизнес-логика)

```bash
make test
```

9 тестов: сервис департаментов (6) + HTTP-хендлеры (3). Моки генерируются через mockery.

### Интеграционные тесты 

```bash
make test-int
```

6 тестов с реальной PostgreSQL через testcontainers-go.

### Нагрузочное тестирование

```bash
# Установить vegeta
go install github.com/tsenart/vegeta/v12@latest

# Запустить нагрузочный тест
make load-test
```

## Миграции

Управляются через [goose](https://github.com/pressly/goose). Файлы: `migrations/`.

```bash
goose -dir migrations postgres "..." up
```

## Переменные окружения

См. `.env.example`. Приложение загружает `.env` через godotenv, если он есть.
