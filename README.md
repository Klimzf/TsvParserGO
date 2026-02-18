## Функциональность
- Мониторинг папки `input` на появление новых `.tsv` файлов.
- Проверка структуры, извлечение данных, запись в БД.
- Создание PDF‑отчётов для каждого `UnitGUID` (поддержка кириллицы).
- Логирование всех ошибок в единый файл `logs/errors.log`.
- HTTP API для получения сообщений по GUID устройства.

## Требования
- Go 1.21+
- MySQL 5.7+
- Шрифт DejaVuSans.ttf для PDF

## Установка и запуск

### 1. Клонируйте репозиторий
```bash
git clone <url>
cd "ваша папка проекта"
```

### 2. Создайте базу данных
```sql
CREATE DATABASE device_data CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. Настройте .env
```txt
DB_HOST=localhost
DB_PORT=3306
DB_USER=your_user
DB_PASSWORD=your_password
DB_NAME=device_data

WATCH_DIR=./input
OUTPUT_DIR=./output
ERROR_LOG_PATH=./logs/errors.log

SERVER_PORT=8080
```

### 4. Загрузите зависимости
```bash
go mod download
```

### 5. Запустите приложение
```bash
go run main.go
```

## Пример запроса к API
```text
GET /api/device-data?unit_guid=<GUID>&page=1&limit=10
```