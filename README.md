# gostat

Микросервис на языке Go, предоставляющий данные о состоянии памяти и сборщика мусора в формате Prometheus.

## Функционал
- Сбор метрик `runtime.MemStats`.
- Интеграция с `pprof` для анализа профиля кучи (heap) и CPU.
- Настройка параметров через переменные окружения.
- Эндпоинт для имитации нагрузки на память.

## Настройка
Создайте файл `.env` в корне проекта:
```env
SERVER_PORT=8080
GC_PERCENT=100
```

## Использование

1. Запуск сервера:

```bash
    go run .
```
2. Основные эндпоинты:
* GET /metrics - Метрики для Prometheus.
* GET /debug/pprof/ - Инструменты профилирования.
* GET /waste - Генерация 20МБ временных данных для теста GC.
   
## Пример метрик

```text
# HELP go_mem_alloc_bytes Current heap allocation
# TYPE go_mem_alloc_bytes gauge
go_mem_alloc_bytes 342536
# HELP go_gc_count Number of GC cycles
# TYPE go_gc_count counter
go_gc_count 4
```



