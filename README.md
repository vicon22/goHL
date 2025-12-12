# Go Microservice - Высоконагруженный микросервис

Полнофункциональный микросервис на языке Go для управления пользователями с поддержкой высокой нагрузки.

## Возможности

- ✅ RESTful API для CRUD операций с пользователями
- ✅ Конкурентная обработка с использованием goroutines
- ✅ Rate limiting (1000 запросов в секунду)
- ✅ Метрики Prometheus для мониторинга
- ✅ Интеграция с MinIO (S3-совместимое хранилище)
- ✅ Контейнеризация с Docker и docker-compose
- ✅ Асинхронное логирование и уведомления

## Структура проекта

```
go-microservice/
├── main.go                          # Точка входа приложения
├── handlers/                        # HTTP обработчики
│   ├── user_handler.go              # Обработчики для пользователей
│   └── integration_handler.go       # Обработчики для интеграции
├── services/                        # Бизнес-логика
│   ├── user_service.go              # Сервис для работы с пользователями
│   └── integration_service.go       # Сервис для интеграции с MinIO
├── models/                          # Модели данных
│   └── user.go                      # Модель пользователя
├── utils/                           # Утилиты
│   ├── logger.go                    # Логирование
│   └── rate_limiter.go              # Rate limiting
├── metrics/                         # Метрики
│   └── prometheus.go                # Prometheus метрики
├── go.mod                           # Зависимости Go
├── go.sum                           # Checksums зависимостей
├── Dockerfile                       # Docker образ
├── docker-compose.yml               # Docker Compose конфигурация
└── README.md                        # Документация
```

## Требования

- Go 1.22 или выше
- Docker и Docker Compose (для контейнеризации)
- MinIO (для S3-совместимого хранилища, опционально)

## Установка и запуск

### Локальный запуск

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd go-microservice
```

2. Установите зависимости:
```bash
go mod download
```

3. Запустите MinIO (опционально):
```bash
docker run -d -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"
```

4. Запустите приложение:
```bash
go run main.go
```

Или с параметрами:
```bash
go run main.go -port 8080 \
  -minio-endpoint localhost:9000 \
  -minio-access-key minioadmin \
  -minio-secret-key minioadmin \
  -minio-bucket users
```

### Запуск с Docker Compose

1. Соберите и запустите все сервисы:
```bash
docker-compose up --build
```

2. Приложение будет доступно по адресу: `http://localhost:8080`
3. MinIO консоль: `http://localhost:9001` (minioadmin/minioadmin)

## API Endpoints

### Пользователи

- `GET /api/users` - Получить список всех пользователей
- `GET /api/users/{id}` - Получить пользователя по ID
- `POST /api/users` - Создать нового пользователя
- `PUT /api/users/{id}` - Обновить пользователя
- `DELETE /api/users/{id}` - Удалить пользователя

### Интеграция

- `GET /api/integration/users/{id}/storage` - Получить данные пользователя из хранилища

### Мониторинг

- `GET /metrics` - Метрики Prometheus
- `GET /health` - Health check

## Примеры использования

### Создание пользователя

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

### Получение всех пользователей

```bash
curl http://localhost:8080/api/users
```

### Получение пользователя по ID

```bash
curl http://localhost:8080/api/users/1
```

### Обновление пользователя

```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "email": "jane@example.com"}'
```

### Удаление пользователя

```bash
curl -X DELETE http://localhost:8080/api/users/1
```

### Просмотр метрик

```bash
curl http://localhost:8080/metrics
```

## Нагрузочное тестирование

### Использование wrk

```bash
# Установка wrk (macOS)
brew install wrk

# Нагрузочное тестирование
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

### Ожидаемые результаты

- **RPS**: > 1000 запросов в секунду
- **Latency**: < 10 мс
- **Ошибки**: 0

## Метрики Prometheus

Приложение предоставляет следующие метрики:

- `http_requests_total` - Общее количество HTTP запросов (по методам, endpoint и статусу)
- `http_request_duration_seconds` - Длительность запросов (гистограмма)
- `http_active_requests` - Количество активных запросов
- `http_errors_total` - Количество ошибок (по методам, endpoint и типу ошибки)

## Rate Limiting

Приложение использует rate limiter с ограничением:
- **1000 запросов в секунду**
- **Burst**: 5000 запросов

При превышении лимита возвращается статус `429 Too Many Requests`.

## Конкурентная обработка

Приложение использует goroutines для:

1. **Асинхронного логирования** - все операции логируются в фоновом режиме
2. **Отправки уведомлений** - уведомления отправляются асинхронно
3. **Обработки ошибок** - ошибки обрабатываются в отдельных goroutines
4. **Сохранения в хранилище** - данные сохраняются в MinIO асинхронно

## Технологии

- **Go 1.22+** - Язык программирования
- **gorilla/mux** - HTTP роутинг
- **minio-go** - Клиент для S3-совместимого хранилища
- **golang.org/x/time/rate** - Rate limiting
- **prometheus/client_golang** - Сбор метрик
- **Docker** - Контейнеризация
- **MinIO** - S3-совместимое хранилище

