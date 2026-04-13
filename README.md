# REST API Currency Application

---

## Структура проекта

- `build/` - файлы для сборки Docker-образов.
- `deploy/` - конфигурации `docker-compose.yml` для запуска.
- `reports/` - артефакты и отчеты безопасности.
- `internal/` - приватная код приложения.
- `pkg/` - открытые вспомогательные пакеты и утилиты.

---

## Запуск
> [*Ссылка на Docker Hub с актуальными образами приложения*](https://hub.docker.com/r/slugplayworking/currency-app-min)

### 1. Создайте и настройте файл `.env`

| Переменная | Описание | Значение по умолчанию |
|---|---|---|
| `SERVICE_NAME` | Имя сервиса | `currency` |
| `VERSION` | Версия приложения | `1.0.0` |
| `AUTHOR` | Автор | `m.nasonov` |
| `PORT` | Порт для запуска сервера | `8000` |
| `CURRENCY_URL`| URL API Центробанка | `https://www.cbr.ru/scripts/XML_daily_eng.asp` |
| `IMAGE_NAME` | Полное название контейнера для запуска через Compose | `slugplayworking/currency-app-min:latest` |

### 2а. Запуск через Docker Compose
- **Запуск стандартной версии**
    ```bash
    docker compose -f deploy/docker-compose.yml --env-file .env up -d
    ```

- **Запуск защищенной версии**
    ```bash
    docker compose -f deploy/docker-compose.hardened.yml --env-file .env up -d
    ```


### 2б. Локальный запуск
1.  **Установите зависимости:**
    ```bash
    go mod tidy
    ```

2.  **Запустите приложение:**
    ```bash
    go run main.go
    ```

---

## API

### Информация о сервисе
`GET /info` - возвращает базовую информацию о приложении.

### Получение курсов валют
`GET /info/currency` - возвращает курсы валют.

**Параметры запроса:**
- `date` (опционально) - дата в формате `YYYY-MM-DD` для получения курсов. По умолчанию используется текущий день.
- `currency` (опционально) - код валюты (например, `USD`, `EUR`) для получения курса только по ней.

---

## Что можно улучшить
- Домашняя работа №1
  1. **Обработка ошибок**
  2. Механизм **кэширования** курсов валют ⭐️
  3. Добавить health-эндпоинты: `"/health/readiness"` и `"/health/liveness"`
  4. Механизм **Gracefull Shutdown**
  5. **OpenApi** документация
- Домашняя работа №3
  1. Интегрировать **Unit-тесты**
  2. Перевезти **Jenkins в IaC** подход
  3. Отделить инфраструктурную часть в Infra репозиторий
  4. Интегрировать **инструменты безопасности**
- Домашняя работа №4
  1. Использовать для сборки buildah
  2. Реализовать DAST + k6 tests
  3. Разделить сборку staging и production образа
  4. Перевезти артефакты на DefectDojo
  5. Доработать SAST semgrep stage
  6. Реализовать Conditional stages
  7. Подключить Vault для хранения секретов и secret.key от Jenkins(позже)
  8. Реализовать Pre-commit hooks