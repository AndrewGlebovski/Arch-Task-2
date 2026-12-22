# ФизBuild

## Архитектура

```
┌──────────┐      HTTP/JSON + multipart      ┌────────────────┐
│  Client  │ ──────────────────────────────► │   API Gateway  │
│          │ ◄────────────────────────────── │ (orchestrator) │
│          │                                 │      :8080     │
│          │                                 └───────┬────────┘
└──────────┘                                         │
                                         ┌───────────┴────────────┐
                                         ▼                        ▼
                                 ┌──────────────┐         ┌──────────────┐
                                 │ File Storing │         │ File Analysis│
                                 │   Service    │ ◄────── │    Service   │
                                 │    :8081     │   GET   │    :8082     │
                                 └──────┬───────┘         └──────┬───────┘
                                        │                        │
                                  files/ на диске         reports в памяти
                                 metadata в памяти
```

| Сервис | Отвечает за |
|---|---|
| **File Storing** (`cmd/store`) | приём файла, физическое хранение байтов, метаданные сдачи (`submission_id`, `file_id`, `student`, `assignment_id`, `filename`, `size`), выдача метаданных и сырых байтов |
| **File Analysis** (`cmd/analyze`) | приём запроса на анализ по `submission_id`, получение метаданных и байтов из Store, эвристики, хранение и выдача отчета, список отчетов по конкретному заданию |
| **API Gateway** (`cmd/gateway`) | единая точка входа, валидация multipart, оркестрация, агрегация списка отчетов, трансляция ошибок downstream |

Архитектурные решения:

1. Analyze ходит в Store сам за файлом и метаданными, а не получает данные от Gateway.
2. Метаданные и отчеты in-memory, файлы на диске. Сервис пользуется интерфейсом `Repository`, так что подход можно поменять.

## User flow

### Студент сдаёт работу

1. `POST /api/v1/submissions` с `multipart/form-data`: `student`, `assignment_id`, `file`.
2. Gateway сохраняет файл в Store => получает `submission_id` и `file_id`.
3. Gateway запускает анализ в Analyze => получает `report`.
4. Ответ `201 {submission, report}` - студент видит, какие проверки провалились.

### Преподаватель смотрит сводку

1. `GET /api/v1/assignments/{assignment_id}/reports`.
2. Gateway запрашивает `GET /api/v1/assignments/{id}/reports` у Analyze.
3. Ответ: `total`, `success_count`, `failed_count` + список отчетов по посылкам.

### Пересмотр той же посылки

`POST /api/v1/submissions/{id}/reanalyze` - перезапуск эвристик по уже сохранённому файлу. Используется, когда первый анализ упал из-за недоступности Analyze, или когда эвристики обновились.

## Сценарий сдачи

`POST /api/v1/submissions` (multipart: `student`, `assignment_id`, `file`)

| # | Откуда | Куда | Что происходит |
|---|---|---|---|
| 1 | Client | Gateway | `POST /api/v1/submissions`, multipart |
| 2 | Gateway | Store | `POST /api/v1/files` (multipart) - запись файла `<data>/files/{file_id}` + регистрация `Submission` в памяти |
| 3 | Store | Gateway | `201 {submission_id, file_id, student, assignment_id, filename, size, created_at}` |
| 4 | Gateway | Analyze | `PUT /api/v1/reports/{submission_id}` |
| 5 | Analyze | Store | `GET /api/v1/submissions/{submission_id}` |
| 6 | Store | Analyze | `200 {submission_id, file_id, student, assignment_id, filename, size, created_at}` |
| 7 | Analyze | Store | `GET /api/v1/files/{file_id}/raw` |
| 8 | Store | Analyze | Файл, отправленный студентом |
| 9 | Analyze | - | Прогоняет эвристики, сохраняет `Report` |
| 10 | Analyze | Gateway | `200 report` |
| 11 | Gateway | Client | `201 {submission, report}` |

## Алгоритм проверки

### Проверки

| # | Check | Критичная | Что проверяет |
|---|---|---|---|
| 1 | `non_empty` | да | `len(data) > 0` |
| 2 | `archive_valid` | да | `.zip`/`.tar.gz` открывается, не пустой; одиночный файл считается валидным |
| 3 | `has_readme` | нет | есть файл, начинающийся с `readme` |

### Агрегация

Если провалена любая критичная проверка, то `status = failed`, `success = false`. Если провалена любая некритичная, то `status = warning`, `success = false`. Иначе `status = ok`, `success = true`. Критичные проверки выделены отдельно, так как при провале проверять работу дальше нельзя.

## Обработка сбоев

Gateway синхронно вызывает Store и Analyze. Все ошибки downstream пересылаются клиенту с указанием сервиса, который упал. Если сервис прислал `{"error":{"code","message"}}`, то код и статус сохраняются.

### Store недоступен на шаге сохранения

`POST /api/v1/submissions` => `503`:

```json
{"error":{"code":"store_unavailable","message":"file store service is unavailable"}}
```

Ничего не сохранено, `submission_id` не выдаётся.

### Store сохранил посылку, но Analyze недоступен

Файл и `submission_id` уже в Store. Gateway возвращает `503` с `submission_id`:

```json
{
  "error": {
    "code": "analysis_unavailable",
    "message": "file analysis service is unavailable",
    "submission_id": "550e8400-e29b-41d4-a716-446655440000",
  }
}
```

Когда Analyze поднялся - `POST /api/v1/submissions/{id}/reanalyze` доведет сценарий до конца.

### Analyze недоступен на `GET /submissions/{id}`

Gateway возвращает `200` с заполненным `submission`, `report: null` и `warning`:

```json
{
  "submission": { ... },
  "report": null,
  "warning": "analysis_unavailable: file analysis service is unavailable"
}
```

Преподаватель видит, что студент сдал, даже если анализ временно лежит.

### Store недоступен во время анализа

Analyze возвращает `502 store_unavailable` (не смог скачать файл/метаданные). Gateway транслирует этот статус и код.

## Роль ИИ

| Я | ИИ |
|---|---|
| User Flow, REST API, структура проекта | Реализация, спецификация OpenAPI, консультация |

## Запуск

Скрипт поднимает все сервисы: `gateway` на `localhost:8080`, `store` на `localhost:8081`, `analyze` на `localhost:8082`

```bash
./scripts/deploy.sh
```

### Статус

```bash
curl -s localhost:8080/health
curl -s localhost:8081/health
curl -s localhost:8082/health
```
