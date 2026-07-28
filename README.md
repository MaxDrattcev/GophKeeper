# GophKeeper

Клиент-серверное приложение для хранения приватных данных (логины/пароли, текст, банковские карты, бинарные файлы). Данные шифруются на клиенте; сервер хранит только зашифрованные payload и метаданные.

## Архитектура

- **Сервер**: gRPC API, PostgreSQL, MinIO (бинарные файлы), JWT + refresh tokens
- **Клиент**: CLI на Cobra, локальная SQLite БД, AES-GCM шифрование (ключ из пароля через scrypt)
- **Синхронизация**: двусторонняя — push локальных изменений + pull удалённых с `since`; конфликты версий возвращаются клиенту
- **Протокол**: gRPC + Protocol Buffers (бинарный протокол)

```
┌─────────────┐     gRPC      ┌──────────────┐     SQL      ┌────────────┐
│ CLI Client  │ ────────────► │ gRPC Server  │ ───────────► │ PostgreSQL │
│ SQLite+AES  │               │ Auth+Keeper  │              └────────────┘
└─────────────┘               └──────┬───────┘
                                     │ object API
                                     ▼
                               ┌────────────┐
                               │   MinIO    │
                               └────────────┘
```

## Требования

- Go 1.26+
- Docker и Docker Compose (для PostgreSQL и MinIO)
- Make (опционально, для удобных команд)

## Быстрый старт

### 1. Инфраструктура

```bash
make docker-up      # PostgreSQL + MinIO
make docker-wait    # дождаться готовности
```

Или вручную:

```bash
docker compose up -d
cp .env.example .env   # при необходимости изменить порты
```

Стек по умолчанию (`docker-compose.yml`):

| Сервис | Адрес | Учётные данные |
|--------|-------|----------------|
| PostgreSQL | `localhost:5432` | `gophkeeper` / `gophkeeper` / `goph_keeper` |
| MinIO API | `localhost:9000` | `minioadmin` / `minioadmin` |
| MinIO Console | `localhost:9001` | — |

Для docker-compose используйте конфиг `config/server_config.docker.yaml`.

### 2. Сервер

```bash
make run-server
# или
go run ./cmd/server -c config/server_config.docker.yaml
```

Миграции применяются **автоматически** при старте сервера.

### 3. Клиент

```bash
make build
./bin/gophkeeper register -l user1 -p pass123
./bin/gophkeeper add text --data "заметка" -p pass123
./bin/gophkeeper sync -p pass123
```

Локальные данные: `~/.gophkeeper/gophkeeper.db`, файлы: `~/.gophkeeper/files/`.

## Makefile

```bash
make help               # все команды
make build              # bin/server + bin/gophkeeper
make run-server         # docker + сервер
make run-client ARGS="version"
make test               # unit-тесты
make test-cover         # unit-тесты + покрытие
make test-integration   # интеграционные тесты (Docker)
make test-all           # unit + integration
make docker-up          # поднять PostgreSQL + MinIO
make docker-down        # остановить контейнеры
make migrate            # миграции вручную (опционально)
```

## CLI

Глобальные флаги:

| Флаг | Описание |
|------|----------|
| `-c, --config` | Путь к конфигу клиента |
| `-l, --login` | Логин (для авто re-auth после logout) |
| `-p, --password` | Пароль аккаунта |

### Аутентификация

```bash
gophkeeper register -l user1 -p pass123
gophkeeper login -l user1 -p pass123
gophkeeper logout
gophkeeper list -p pass123          # авто re-auth по last_login
```

### CRUD

```bash
# Добавление
gophkeeper add text --data "заметка" --metadata "work"
gophkeeper add credentials --login site --cred-password secret --metadata "site"
gophkeeper add card --number 4111 --holder "IVAN" --exp 12/30 --cvv 123
gophkeeper add binary --file ./doc.pdf --metadata "docs"

# Просмотр и список
gophkeeper list
gophkeeper list -t text
gophkeeper get <uuid>

# Редактирование (локально, затем sync)
gophkeeper edit <uuid> --data "новый текст"
gophkeeper edit <uuid> --metadata "новая метка"
gophkeeper edit <uuid> --cred-login newuser --cred-password newpass
gophkeeper edit <uuid> --number 5555 --holder "PETR"
gophkeeper edit <uuid> --file ./updated.pdf

# Удаление
gophkeeper delete <uuid>
```

### Синхронизация

```bash
gophkeeper sync -p pass123
```

Отчёт: `applied`, `reconciled`, `remote`, `conflicts`. При конфликтах exit code = 1.

## Конфигурация

### Сервер

| Файл | Назначение |
|------|------------|
| `config/server_config.example.yaml` | шаблон для локальной разработки |
| `config/server_config.yaml` | ваш локальный конфиг (**не коммитить**, в `.gitignore`) |
| `config/server_config.docker.yaml` | для docker-compose |

Первый запуск без docker-compose:

```bash
cp config/server_config.example.yaml config/server_config.yaml
# отредактируйте config/server_config.yaml — подставьте свои секреты
```

Параметры: `grpc_address`, `database`, `jwt`, `minio`.

### Переменные окружения сервера

| Переменная | Описание |
|------------|----------|
| `SERVER_CONFIG_PATH` | путь к YAML конфигу |
| `SERVER_GRPC_ADDRESS` | адрес gRPC |
| `SERVER_DSN` | PostgreSQL DSN (перекрывает yaml) |
| `SERVER_MINIO_ENDPOINT` | MinIO endpoint |
| `SERVER_MINIO_ACCESS_KEY` | MinIO access key |
| `SERVER_MINIO_SECRET_KEY` | MinIO secret key |
| `SERVER_MINIO_BUCKET` | имя bucket |
| `SERVER_MINIO_USE_SSL` | `true` / `false` |
| `SERVER_TLS_ENABLED` | включить TLS для gRPC |
| `SERVER_TLS_CERT_FILE` | путь к серверному сертификату |
| `SERVER_TLS_KEY_FILE` | путь к приватному ключу |
| `SERVER_LOG_LEVEL` | уровень логов |
| `SERVER_LOG_FORMAT` | `text` / `json` |

Шаблон: `.env.example`.

### Клиент (`config/client_config.yaml`)

| Переменная | Описание |
|------------|----------|
| `CLIENT_CONFIG_PATH` | путь к конфигу |
| `CLIENT_SERVER_ADDRESS` | адрес сервера |
| `CLIENT_DB_PATH` | путь к SQLite |
| `CLIENT_FILES_DIR` | каталог бинарных файлов |
| `CLIENT_LOG_LEVEL` | уровень логов |
| `CLIENT_TLS_ENABLED` | включить TLS для gRPC |
| `CLIENT_TLS_CA_FILE` | CA для проверки сервера |
| `CLIENT_TLS_SERVER_NAME` | SNI (по умолчанию host из address) |

Пустые `db_path` / `files_dir` → `~/.gophkeeper/`.  
`crypto_salt` не менять после создания данных.

## Тесты

### Unit-тесты

```bash
make test
make test-cover
```

Покрытие бизнес-логики (`internal/...`): **≥ 70%**.

### Интеграционные тесты

End-to-end через gRPC + PostgreSQL + MinIO (testcontainers заменён на `docker-compose.test.yml`):

```bash
make test-integration
```

Сценарии:
- register → login → refresh
- create entry → sync push → get
- update entry

## Структура проекта

```
cmd/server/              — точка входа сервера
cmd/client/              — точка входа CLI
api/proto/gophkeeper/    — protobuf контракты (бинарный протокол)
internal/service/        — бизнес-логика (auth, entries, sync)
internal/grpc/           — gRPC handlers, interceptors, DTO
internal/client/         — CLI app, crypto, sqlite, grpc client
internal/token/          — JWT и refresh tokens
tests/integration/       — интеграционные тесты
migrations/postgres/     — SQL миграции
config/                  — YAML конфиги
docker-compose.yml       — PostgreSQL + MinIO для разработки
docker-compose.test.yml  — изолированный стек для тестов (порты 55432/59000)
Makefile
```

## API (gRPC)

Контракты: `api/proto/gophkeeper/auth.proto`, `keeper.proto`.

- **AuthService**: Register, Login, Refresh
- **KeeperService**: CreateEntry, UpdateEntry, DeleteEntry, GetEntry, Sync, UploadBinary, DownloadBinary

Все методы Keeper требуют JWT в metadata: `authorization: Bearer <token>`.

## TLS для gRPC

По умолчанию TLS **выключен** (удобно для локальной разработки). Для включения:

### 1. Сгенерировать dev-сертификаты

```bash
make generate-certs
# certs/ca.crt, certs/server.crt, certs/server.key
```

### 2. Запустить сервер с TLS

Через env (перекрывает yaml):

```bash
make run-server-tls
```

Или в локальном `config/server_config.yaml` (создайте из `config/server_config.example.yaml`):

```yaml
tls:
  enabled: true
  cert_file: "certs/server.crt"
  key_file: "certs/server.key"
```

### 3. Подключить клиент с TLS

```yaml
# config/client_config.yaml
server:
  tls:
    enabled: true
    ca_file: "certs/ca.crt"
    server_name: "localhost"
```

Или:

```bash
make run-client-tls ARGS="register -l user1 -p pass123"
```

Клиент без TLS не сможет подключиться к TLS-серверу (и наоборот).

## Безопасность

- Пароли пользователей: bcrypt на сервере
- Payload клиента: AES-256-GCM, ключ = scrypt(пароль, salt)
- Бинарные файлы: отдельно в MinIO, ключ `{user_id}/{entry_id}`
- Refresh tokens: SHA-256 hash в БД, ротация при refresh
- gRPC transport: опциональный TLS (см. выше)

## Сборка для других платформ

```bash
make build-linux
make build-windows
make build-macos
```

Или вручную:

```bash
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=1.0.0 -X main.BuildDate=$(date -u +%Y-%m-%d)" -o gophkeeper-linux ./cmd/client
```

## Git: что коммитить

| Коммитить | Не коммитить |
|-----------|--------------|
| исходники, конфиги-шаблоны, `.env.example` | `.env`, `bin/`, `coverage.out` |
| `docker-compose*.yml`, `Makefile`, миграции | бинарники `gophkeeper`, `server` |

## Лицензия

Учебный проект (Яндекс Практикум).
