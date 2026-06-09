# forge — проектирование движка

Дизайн metadata-driven движка сущностей. Документ описывает **модель данных
мета-сущности**, **роль forge (control plane)**, **систему типов**, **поток генерации
миграций** (описание сущности → SQL-миграция для сервиса) и **раскладку по слоям**.

> Контекст и суть проекта — в корневом `CLAUDE.md`. Здесь — инженерный дизайн.

---

## 1. Control plane vs данные сервисов (ключевая идея)

forge — это **control plane**: он хранит *описания* сущностей и генерит из них миграции.
Сами **данные forge у себя НЕ хранит** — таблицы создаются в БД каждого сервиса.

| Слой | Что это | Где живёт | Кто управляет |
|------|---------|-----------|----------------|
| **Каталог** (в forge) | *Описания* пользовательских сущностей (entity + поля + связи) | PostgreSQL forge, фиксированные таблицы | Ручные миграции `migrations/`, доступ через `mobone` |
| **Данные сущностей** (в сервисах) | Реальные таблицы/индексы, где лежат *строки* (`crm.user`, …) | БД самого сервиса (PG / CH / ES) | **Сам сервис**: накатывает миграции, сгенерённые forge, и пишет данные напрямую |

Аналитик в конструкторе работает с **каталогом** (описывает сущность как данные).
По описанию forge **генерит SQL-миграцию**, а **сервис применяет её у себя** штатным
`golang-migrate` (Вариант A, см. `CLAUDE.md §7`). forge доступа к боевым БД не имеет и
DDL сам не выполняет.

---

## 2. Модель данных мета-сущности (каталог в PG)

Три связанные сущности каталога. Имена — машинные (`code`), валидируются регэкспом
(как `event_type` в airo: `^[a-zA-Z][a-zA-Z0-9_\-.]{1,254}$`).

### 2.1 `Entity` — определение пользовательской сущности

| Поле | Тип | Назначение |
|------|-----|-----------|
| `id` | uuid | PK |
| `namespace` | string | сервис/проект-владелец (изоляция; см. §5a) |
| `code` | string | машинное имя → имя таблицы/индекса в data-plane (`UNIQUE(namespace, code)`) |
| `title` | string | человекочитаемое имя (возможно `I18nFieldSt`) |
| `description` | text | инструкция/описание от аналитика |
| `storage` | enum | целевое хранилище data-plane: `pg` \| `ch` \| `elastic` |
| `status` | enum | жизненный цикл: `draft` \| `active` \| `archived` |
| `revision` | int | версия определения (для diff'а при re-apply) |
| `applied_revision` | *int | какая ревизия материализована в data-plane (nil = ещё не provisioned) |
| `created_at` / `modified_at` | timestamptz | аудит |

Связи: `Entity 1—N Field`, `Entity 1—N Relation (from)`.

### 2.2 `Field` — атрибут/колонка сущности

| Поле | Тип | Назначение |
|------|-----|-----------|
| `id` | uuid | PK |
| `entity_id` | uuid | FK → Entity |
| `code` | string | имя колонки/поля в data-plane |
| `title` | string | человекочитаемое имя |
| `description` | text | инструкция |
| `type` | enum | **forge-тип** (storage-agnostic, см. §3) |
| `required` | bool | NOT NULL |
| `is_primary` | bool | входит в первичный ключ (PK; может быть составным) |
| `is_unique` | bool | уникальность |
| `is_indexed` | bool | строить индекс |
| `default_value` | *string | значение по умолчанию (как литерал) |
| `position` | int | порядок поля |

Инвариант: у каждой `Entity` должен быть ≥1 `Field` с `is_primary = true`.

### 2.3 `Relation` — связь PK/FK между сущностями

| Поле | Тип | Назначение |
|------|-----|-----------|
| `id` | uuid | PK |
| `code` | string | имя связи |
| `from_entity_id` / `from_field_id` | uuid | сторона FK |
| `to_entity_id` / `to_field_id` | uuid | сторона PK (на что ссылаемся) |
| `kind` | enum | `one_to_one` \| `one_to_many` \| `many_to_many` |
| `on_delete` | enum | `restrict` \| `cascade` \| `set_null` |

Инварианты: `to_field` должен быть `is_primary`/`is_unique`; типы `from_field` и
`to_field` совместимы. Физический FK-constraint строится только если **обе** сущности
в storage `pg`; для CH/ES связь логическая (валидируется на стороне движка/ingestion).

---

## 3. Система типов (forge-тип → нативный тип хранилища)

Поле описывается storage-agnostic `forge-типом`; provisioner маппит его в нативный тип
выбранного хранилища.

| forge type | PostgreSQL | ClickHouse | Elasticsearch |
|------------|-----------|------------|----------------|
| `string`   | `varchar` | `String` | `keyword` |
| `text`     | `text` | `String` | `text` |
| `int`      | `bigint` | `Int64` | `long` |
| `float`    | `double precision` | `Float64` | `double` |
| `decimal`  | `numeric` | `Decimal` | `scaled_float` |
| `bool`     | `boolean` | `UInt8` | `boolean` |
| `datetime` | `timestamptz` | `DateTime64(3)` | `date` |
| `date`     | `date` | `Date` | `date` |
| `uuid`     | `uuid` | `UUID` | `keyword` |
| `json`     | `jsonb` | `String` (или `JSON`) | `object` / `flattened` |

Таблица маппинга — источник истины, живёт в `internal/domain/entity` (или
`internal/constant`). Расширяется без правок остальной логики.

---

## 4. Поток генерации миграции (описание → миграция → БД сервиса)

forge сам DDL не выполняет: он **генерит миграцию**, а применяет её сам сервис
(Вариант A, `CLAUDE.md §7`).

```
[Конструктор фронта]
        │  gRPC: CreateEntity / Update (правки описания, status=draft)
        ▼
[forge: каталог]  валидация + сохранение описания (PG forge, mobone), revision++
        │  gRPC: GenerateMigration(id) / "Применить"
        ▼
[forge: генератор миграций]
        │ 1. загрузить описание (revision = N)
        │ 2. diff с последним сгенерённым (revision = N-1)
        │ 3. выбрать генератор по storage (pg | ch | elastic)
        │ 4. выдать SQL-миграцию vN (CREATE/ALTER) + положить в очередь namespace
        ▼ (сервис тянет сам)
[forge-клиент в сервисе]  на старте/деплое: GetPendingMigrations(namespace)
        ▼
[golang-migrate сервиса]  применяет vN к СВОЕЙ БД; пишет в schema_migrations
        ▼
[БД сервиса]  CREATE TABLE crm.user (...) — данные живут здесь
```

### Версионирование и эволюция схемы

- Миграции **версионированы** (`revision` описания → версия миграции). Что накатано —
  знает **сам сервис** (его `schema_migrations`), forge хранит лишь последнюю сгенерённую.
- Аддитивные правки (новое поле, индекс) → `ALTER TABLE ADD ...`.
- **Разрушающие** (drop поля, сужение типа) — отдельная миграция с явным подтверждением.
- ES: несовместимые правки → reindex через алиасы (паттерн `airo/.../es_bootstrap`).

---

## 5. Раскладка по слоям (стандарт mechta-market)

```
internal/
  domain/entity/
    model/            Entity, Field, Relation, перечисления Storage/Status/FieldType,
                      таблица маппинга forge-тип → нативный тип; инварианты-валидаторы
    service/          доменный сервис каталога (CRUD описаний + проверка инвариантов)
    repo/db/          mobone-репозиторий каталога (PG forge)
  usecase/entity/     валидация запросов фронта, оркестрация
  handler/grpc/       gRPC API конструктора (List/Get/Create/Update/Delete)
  handler/grpc/dto/   маппинг proto ↔ доменные модели каталога
  service/migrationgen/       ← генератор миграций (Фаза 2)
    generator.go      интерфейс: Diff(prev, cur def) → ops; Render(ops, storage) → SQL
    pg/ ch/ es/       рендер DDL под конкретное хранилище
migrations/           ручные миграции ТОЛЬКО для таблиц каталога forge
api/proto/forge_v1/   контракты конструктора
```

Поток зависимостей — по `CLAUDE.md §4`: `handler → usecase → {domain service, migrationgen}`,
`domain service → repo`.

---

## 5a. Как сущность «появляется» в сервисе

forge — **control plane**, не gateway. Сервис **не ходит в forge за данными в рантайме**:

1. Аналитик в forge заводит/правит описание `user` для `namespace=crm`.
2. forge генерит миграцию `vN` для хранилища этой сущности.
3. forge-клиент в CRM (тонкая общая либа) на старте/деплое тянет `GetPendingMigrations("crm")`
   и накатывает их штатным `golang-migrate`.
4. Таблица `crm.user` появляется **в БД CRM**; сервис пишет/читает её **напрямую**, своим кодом.

Итог: forge в рантайме сервиса не участвует, доступа к боевым БД не имеет, схема едет
вместе с деплоем кода → код и таблица согласованы.

### Namespace (изоляция между сервисами)

- Каждое описание принадлежит **`namespace`** (сервис/проект). `user` в `crm` и в `shop` —
  независимы. `UNIQUE(namespace, code)`.
- Миграции выдаются по namespace: сервис тянет только свои.

## 6. Фазы реализации

1. **Каталог (текущая).** Миграции таблиц каталога forge; domain/entity
   (model/service/repo); usecase CRUD; gRPC API + proto. Конструктор уже хранит описания.
2. **Генератор миграций.** `Diff` описаний + `Render` SQL под PG (затем CH/ES);
   API `GetPendingMigrations(namespace)`.
3. **Клиент-либа для сервисов.** Тянет миграции своего namespace и накатывает локально
   через `golang-migrate`.

---

## 7. Открытые вопросы (решить до фазы 2)

- **Доставка миграций:** только pull по API (форге-клиент тянет) или ещё и PR с `.sql`
  в репозиторий сервиса?
- **Составной PK и автогенерация id:** неявный `id uuid` по умолчанию или PK всегда
  задаёт аналитик через `is_primary`?
- **many_to_many:** генерить связующую таблицу автоматически (PG) или требовать явную
  сущность-связку?
- **Разрушающие правки:** как подтверждать drop/сужение типа в конструкторе.
