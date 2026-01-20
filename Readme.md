## Описание проекта

RESTful API для управления подписками на основе Go, Gin и PostgreSQL. Проект предоставляет полный набор CRUD операций для работы с подписками, включая расчет общей стоимости.

## Технологический стек

- **Go 1.25.5** - язык программирования
- **Gin** - веб-фреймворк
- **PostgreSQL 16** - база данных
- **Docker & Docker Compose** - контейнеризация
- **Alpine Linux** - базовый образ контейнеров

## Структура проекта

**text**

```
├── cmd/api/                 # Точка входа приложения
├── modules/
│   └── subscriptions/       # Модуль подписок
│       ├── http/           # HTTP-слой (роутинг, регистрация)
│       ├── handlers/       # Обработчики запросов
│       ├── repository/     # Слой доступа к данным
│       └── usecase/        # Бизнес-логика
├── migrations/             # Миграции базы данных
├── logs/                   # Логи приложения
├── pgdata/                 # Данные PostgreSQL
├── Dockerfile             # Конфигурация Docker
├── docker-compose.yml     # Docker Compose конфигурация
└── .env                   # Переменные окружения
```

## Быстрый запуск

### Требования

- Docker 20.10+
- Docker Compose 2.0+

### Запуск с помощью Docker Compose

**bash**

```
# Клонирование репозитория (если необходимо)
# git clone <repository-url>
# cd <project-directory>

# Запуск приложения
docker-compose up --build
```

После запуска приложение будет доступно по адресу: `http://localhost:8081`

### Остановка приложения

**bash**

```
# Остановка с сохранением данных
docker-compose down

# Полная очистка (включая тома)
docker-compose down -v
```

## Конфигурация

### Переменные окружения (.env)

| Переменная  | Значение по умолчанию | Описание                             |
| --------------------- | ---------------------------------------- | -------------------------------------------- |
| `BASE_DIR`          | `.`                                    | Базовый каталог проекта |
| `POSTGRES_USER`     | `admin`                                | Пользователь PostgreSQL          |
| `POSTGRES_PASSWORD` | `admin`                                | Пароль PostgreSQL                      |
| `POSTGRES_DB`       | `go-gin-test`                          | Имя базы данных                 |
| `DB_HOST`           | `postgres`                             | Хост базы данных               |
| `DB_PORT`           | `5432`                                 | Порт базы данных               |
| `SERVER_PORT`       | `8080`                                 | Порт приложения                |
| `SERVER_HOST`       | `0.0.0.0`                              | Хост приложения                |
| `LOG_LEVEL`         | `info`                                 | Уровень логирования        |
| `ENVIRONMENT`       | `development`                          | Окружение (development/production)  |
| `GIN_MODE`          | `release`                              | Режим работы Gin                  |

### Портовая конфигурация

- **Приложение** : `localhost:8081` → `контейнер:8080`
- **База данных** : `localhost:5430` → `контейнер:5432`

## API Endpoints

### Подписки (Subscriptions)

#### GET `/subscriptions`

Получить список всех подписок.

**Ответ:**

**json**

```json
    {
        “service_name”: “Yandex Plus”,
        “price”: 400,
        “user_id”: “60601fee-2bf1-4721-ae6f-7636e79a0cba”,
        “start_date”: “07-2025”,
        “start_date”: “08-2025”
    }
```
Возможные ключи-фильтры:
user_id - uuid
service_name - string
start_date - string (mm-yyyy)
end_date - string (mm-yyyy)


#### POST `/subscriptions`

Создать новую подписку.

**Тело запроса:**

**json**

```json
    {
        “service_name”: “Yandex Plus”,
        “price”: 400,
        “user_id”: “60601fee-2bf1-4721-ae6f-7636e79a0cba”,
        “start_date”: “07-2025”,
        “start_date”: “08-2025”
    }
```

#### PATCH `/subscriptions`

Обновить существующую подписку.

**Тело запроса:**

**json**

```json
    {
        “service_name”: “Yandex Plus”,
        “price”: 400,
        “user_id”: “60601fee-2bf1-4721-ae6f-7636e79a0cba”,
        “start_date”: “07-2025”,
        “start_date”: “08-2025”
    }
```

#### DELETE `/subscriptions`

Удалить подписку.

**Параметры запроса:**

- `user_id` - идентификатор пользователя (обязательный)
- `service_name` - идентификатор сервиса (обязательный)

#### GET `/subscriptions/totalCost`

Получить общую стоимость всех подписок.

Возможные ключи-фильтры:
user_id - uuid
service_name - string
start_date - string (mm-yyyy)
end_date - string (mm-yyyy)

## Варианты запуска

### 1. Запуск в Docker (рекомендуемый)

**bash**

```
# Сборка и запуск
docker-compose up --build

# Запуск в фоновом режиме
docker-compose up -d

# Просмотр логов
docker-compose logs -f app
```

### 2. Запуск локально (без Docker)

**bash**

```
# Установка зависимостей
go mod download

# Сборка приложения
go build -o app ./cmd/api

# Запуск PostgreSQL (требуется установленный PostgreSQL)
# Настройка переменных окружения в соответствии с .env

# Запуск приложения
./app
```

## Логгирование

Приложение использует структурированное логгирование в формате JSON:

- **Логи приложения** : `./logs/app.log`
- **Уровень логирования** : настраивается через `LOG_LEVEL`
- **Формат** : JSON (настраивается через `LOG_FORMAT`)

Просмотр логов:

**bash**

```
# Логи приложения
docker-compose logs app

# Логи базы данных
docker-compose logs postgres

# Просмотр файла логов
tail -f ./logs/app.log
```

## Миграции базы данных

Миграции находятся в директории `/app/migrations` внутри контейнера. Для применения миграций:


## Мониторинг работоспособности

### Проверка здоровья приложения

**bash**

```
# Проверка статуса контейнеров
docker-compose ps

# Проверка логов
docker-compose logs --tail=50

# Проверка доступности API
curl http://localhost:8081/subscriptions
```

### Проверка базы данных

**bash**

```
# Подключение к PostgreSQL
docker-compose exec postgres psql -U admin -d go-gin-test

# Проверка состояния базы данных
docker-compose exec postgres pg_isready -U admin
```

## Разработка

### Структура модуля

Проект использует модульную архитектуру с чистой архитектурой (Clean Architecture):

1. **Handlers** - обработка HTTP запросов
2. **UseCase** - бизнес-логика
3. **Repository** - работа с базой данных
4. **HTTP** - регистрация маршрутов

### Добавление новых endpoint

1. Создайте обработчик в `modules/<module>/handlers/`
2. Добавьте бизнес-логику в `modules/<module>/usecase/`
3. Добавьте методы репозитория в `modules/<module>/repository/`
4. Зарегистрируйте endpoint в `modules/<module>/http/register.go`

## Устранение неполадок

### Приложение не запускается

1. Проверьте, свободны ли порты 8081 и 5430:

**bash**

```
lsof -i :8081
lsof -i :5430
```

2. Проверьте логи:

**bash**

```
docker-compose logs app
```

3. Проверьте конфигурацию базы данных:

**bash**

```
docker-compose exec postgres pg_isready
```

### Проблемы с подключением к базе данных

1. Проверьте переменные окружения:

**bash**

```
docker-compose exec app env | grep DB
```

2. Проверьте доступность базы данных из контейнера приложения:

**bash**

```
docker-compose exec app ping postgres
```

### Очистка окружения

**bash**

```
# Остановка и удаление контейнеров
docker-compose down

# Удаление томов с данными
docker-compose down -v

# Очистка Docker (осторожно!)
docker system prune -a
```

## Безопасность

⚠️ **Внимание** : Данная конфигурация предназначена для разработки. Для продакшн среды:

1. Измените пароли в `.env`
2. Используйте секреты Docker или менеджер секретов
3. Включите HTTPS
4. Настройте файрвол и ограничение доступа
5. Используйте `GIN_MODE=release`
