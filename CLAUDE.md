# CLAUDE.md — forge

Файл-память для Claude Code. Описывает **суть проекта**, его архитектуру и обязательные
конвенции экосистемы **mechta-market**. Читается автоматически в начале каждой сессии.

---

## 1. Суть проекта

**forge** (`github.com/mechta-market/forge`) — это **metadata-driven движок сущностей**
(low-code платформа) для построения аналитических и обработочных доменов **без написания
Go-кода под каждую сущность**.

Идея:

- На фронте через **конструктор** (UML-подобные диаграммы) аналитик описывает сущность:
  - набор **полей** (имя, тип, обязательность, инструкция/описание);
  - **целевое хранилище** для сущности — PostgreSQL, ClickHouse или Elasticsearch;
  - **связи** между сущностями — primary key / foreign key.
- forge хранит **только описание (метаданные)** и по нему **генерирует SQL-миграцию**.
- **Данные forge у себя НЕ хранит.** Реальная таблица создаётся в **БД самого сервиса**
  (например, в CRM), и данные лежат там же. Сервис работает со своей таблицей напрямую.

> 🚫 forge — это **control plane** (конструктор + генератор миграций), а НЕ хранилище
> данных и НЕ gateway. При масштабе ~50 сервисов × ~50 таблиц данные размазаны по сервисам,
> через forge они НЕ проходят. forge держит лишь лёгкий каталог описаний.

**Цель:** не кодить каждый домен вручную (как сейчас в `airo`), а дать движок, в котором
аналитики сами заводят сущности, а forge раздаёт миграции сервисам.

### Связь с airo (важный контекст)

Соседний проект `../airo` — это **CDP** (приём, нормализация, хранение пользовательских
событий → профили). В airo каждый домен (`event`, `event_schema`, `profile`, `segment` …)
**закодирован вручную** на Go по слоистой архитектуре.

forge — следующий шаг: то, что в airo делается через **event processing → появляется
сущность `profile`**, а в будущем `orders`, `sales`, `promotion`, — должно создаваться
**декларативно через движок forge**, а не новым кодом каждый раз.

Концептуально forge обобщает airo'шный `event_schema` (где у `event` уже есть
`Fields{Id, Name, Path, Type, Required}` и целевое хранилище) до **универсального
определения любой сущности с произвольным хранилищем и связями**.

> ⚠️ Сейчас проект — **пустой каркас**: директории слоёв созданы, `go.mod` собран,
> но `.go`-файлов ещё нет. `internal/domain/entity` — это **мета-сущность движка**
> (описание пользовательской сущности), а не случайный пример CRUD.

---

## 2. Технологический стек

| Назначение            | Библиотека / инструмент                              |
|-----------------------|------------------------------------------------------|
| Язык                  | Go 1.26                                               |
| Транспорт / API       | gRPC + grpc-gateway (HTTP/JSON поверх gRPC) + swagger |
| Основная БД           | PostgreSQL — `jackc/pgx/v5`                           |
| ORM-обёртка PG        | `mechta-market/mobone/v2` + `Masterminds/squirrel`   |
| Аналитическое хранилище | ClickHouse — `ClickHouse/clickhouse-go/v2`         |
| Поисковое хранилище   | Elasticsearch — `elastic/go-elasticsearch/v9`        |
| Брокер сообщений      | Kafka — `segmentio/kafka-go`                          |
| Миграции              | `golang-migrate/migrate/v4`                           |
| Наблюдаемость         | Prometheus, Jaeger / OpenTracing                      |
| Конфиг                | `caarlos0/env/v9` + `joho/godotenv`                   |
| Утилиты               | `samber/lo`, `goccy/go-json`, `google/uuid`, gjson/sjson |

---

## 3. Карта проекта

```
api/proto/forge_v1/          gRPC-контракты сервиса (.proto, исходники)
vendor-proto/                внешние proto (common.proto, google/*) — обновляются Makefile
pkg/proto/                   СГЕНЕРИРОВАННЫЙ код protobuf/grpc/gateway (не редактировать руками)
cmd/                         entrypoint (main.go) + сборка (cmd/build/svc)
migrations/                  SQL-миграции PostgreSQL
docs/                        swagger JSON + статические доки (/docs/*)
internal/
  app/                       composition root: DI, серверы, миграции, метрики, трейсинг
  config/                    конфиг из ENV
  constant/                  общие константы
  errs/                      семантические ошибки → common.ErrorRep (gRPC interceptor)
  handler/grpc/              gRPC-хендлеры
  handler/grpc/dto/          маппинг protobuf ↔ доменные модели
  usecase/entity/            usecase-слой: валидация, оркестрация
  domain/
    common/                  общие model / repo(pg) / util (transaction, базовый repo)
    entity/                  МЕТА-СУЩНОСТЬ движка (определение пользовательской сущности)
      model/                 доменные модели
      service/               доменные сервисы (инварианты) + интерфейсы
      repo/db/model/         mobone-модели (ColumnMap-методы)
```

---

## 4. Архитектура и правила зависимостей (обязательно)

Стандарт mechta-market (идентичен `../airo/.aiassistant/rules/architecture.md`).

**Слои:**

- **Transport** (`internal/handler/grpc/*`): работает только с protobuf DTO и
  usecase-интерфейсами. Не лезет напрямую в repo/service.
- **Usecase** (`internal/usecase/*`): входной слой от транспорта. Валидация входных
  параметров, оркестрация доменных сервисов и `internal/service/*`. Вход/выход —
  **доменные модели, не protobuf**. По возможности не зовёт соседние usecase.
- **Domain** (`internal/domain/*`): `model/` (структуры), `service/` (инварианты, логика;
  использует только repo), `repo/` (доступ к хранилищам, подпапки под типы хранилищ/моки).
- **Service** (`internal/service/*`): фоновые процессы и интеграции с внешними системами;
  переиспользуемая логика. Может звать соседние `service/*` и доменные сервисы. Не лезет в usecase.
- **Composition** (`internal/app/`): сборка зависимостей, запуск серверов, миграций, фонов.

**Поток зависимостей (обратные — запрещены):**

```
handler → usecase
usecase → domain service
usecase → service
service → service
service → domain service
domain service → repo
```

К слою `repo` обращается **только** `domain service`.

**Правила:**

- Новая доменная сущность = `model/` + `service/` + `repo/` + usecase + handler.
  Иногда только `model/`, если записи не храним.
- gRPC DTO **не протекают** в доменные сервисы — маппинг живёт в `handler/grpc/dto`.
- Ошибки оборачиваем (`fmt.Errorf("...: %w", err)`), наружу — через `internal/errs`.
- `pkg/proto` и `docs/api.swagger.json` — генерируемые, правятся через Makefile.

---

## 5. Конвенции данных

- **mobone** для PG: repo-модели реализуют `ListColumnMap / PKColumnMap /
  CreateColumnMap / UpdateColumnMap / ReturningColumnMap`.
- **Пагинация начинается с 0** (`Page = 0` — первая страница).
- Списки — через `common.ListParamsSt` / `PaginationInfoSt` (см. `vendor-proto/common/common.proto`).
- Ошибки наружу — `common.ErrorRep` (`code`, `message`, `fields`).
- Мультиязычные поля — `common.I18nFieldSt` (kz / ru / en).
- Транзакции — через `mobone.TransactionManagerI` (`TxFn`), не голый pgx.

---

## 6. Runtime / сборка

- Entry: `cmd/main.go` → `internal/app.App` (Init → Start → Listen → Stop).
- На старте: env (autoload .env) → логгер/метрики/трейсинг → pgx pool → миграции →
  bootstrap хранилищ (CH/ES) → gRPC + HTTP-gateway.
- `/metrics` при `WITH_METRICS=true`; Jaeger при `WITH_TRACING=true` + `JAEGER_ADDRESS`.
- `/healthcheck` (200 OK), `/docs/*` (swagger).
- `make build` → бинарник `cmd/build/svc`.

---

## 7. Дизайн движка и текущее состояние

**Инженерный дизайн движка — в `docs/engine-design.md`** (модель мета-сущности,
два плана схемы, система типов, поток provisioning'а, раскладка по слоям, фазы).

Принятые решения:

- **Каталог определений** хранится в **PostgreSQL forge** (таблица `entity`, поля и связи
  как JSONB; ручные миграции; доступ через mobone). Это всё, что forge хранит у себя.
- **forge данные НЕ хранит и DDL сам не выполняет.** По описанию он **генерирует
  SQL-миграцию**; реальная таблица создаётся в **БД самого сервиса**.
- **Доставка схемы — Вариант A: forge генерит миграцию, сервис применяет.** forge отдаёт
  версионированную миграцию (по API); у сервиса есть тонкий forge-клиент, который тянет
  свои миграции и накатывает их штатным `golang-migrate`. forge **не держит доступ к БД
  сервисов** (нет паролей от 50 баз), схема едет вместе с деплоем кода сервиса → код и
  таблица не рассинхронятся. «Что накатано» отслеживает сам сервис (`schema_migrations`).
- **Изоляция — `namespace`** (сервис/проект): каждое описание принадлежит namespace,
  `UNIQUE(namespace, code)`.

Каркас директорий готов. Фазы реализации:

1. **Каталог** (текущая): миграции forge + domain/entity (model/service/repo) + usecase +
   gRPC API конструктора. forge умеет хранить и редактировать описания.
2. **Генератор миграций**: по описанию (diff revision'ов) → SQL-миграция для PG
   (затем CH/ES). API выдачи миграций по namespace.
3. **Клиент-либа для сервисов**: тянет миграции своего namespace и накатывает локально.

> forge — это **control plane**: хранит описания и генерит из них миграции. Данные живут
> в сервисах. Держим в голове при проектировании `entity` — это описание сущности, а не
> хранилище её строк.
