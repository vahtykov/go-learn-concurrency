# Tasks: Go Concurrency

## Пошаговый маршрут

1) 01_goroutines
- Запуск: `go run ./cmd/01_goroutines`
- Цели: запуск горутин, ожидание через `sync.WaitGroup`.
- Упражнения:
  - Увеличь число воркеров до 10–100.
  - Замерь время выполнения вокруг `wg.Wait()`.
  - Поиграй `runtime.GOMAXPROCS(1)` vs `runtime.NumCPU()`.

2) 02_channels_unbuffered
- Запуск: `go run ./cmd/02_channels_unbuffered`
- Цели: блокировка send/recv на небуферизованном канале.
- Упражнения:
  - Убери `close(ch)` и посмотри, к чему это приводит.
  - Отправь в канал из `main` сверх “парного” recv и поймай deadlock.
  - Посмотри блокировки: `GODEBUG=schedtrace=100,scheddetail=1 go run ...`
  - Трейс: `go run ./cmd/11_trace_unbuffered -out trace.out && go tool trace trace.out`

3) 03_channels_buffered
- Запуск: `go run ./cmd/03_channels_buffered`
- Цели: буфер (cap) и неблокирующие отправки до заполнения.
- Упражнения:
  - Меняй `cap` и наблюдай, где начинается блокировка.
  - Добавь не блокирующую отправку через `select { case ch<-v: default: }`.
  - Сделай таймаут на отправку через `select` + `time.After`.

4) 04_select_timeout
- Запуск: `go run ./cmd/04_select_timeout`
- Цели: ожидание нескольких событий и таймаут.
- Упражнения:
  - Модифицируй длительности, посмотри ветки `select`.
  - Добавь `default` и сравни поведение.

5) 05_context_cancel
- Запуск: `go run ./cmd/05_context_cancel`
- Цели: отмена работы через `context`.
- Упражнения:
  - Замени `WithCancel` на `WithTimeout`/`WithDeadline`.
  - Запусти несколько горутин, передай один `ctx` всем.

6) 06_worker_pool
- Запуск: `go run ./cmd/06_worker_pool`
- Цели: пул воркеров, очередь `jobs`, сбор `results`.
- Упражнения:
  - Меняй `numWorkers` и `numJobs`, добавь `time.Sleep` в воркер.
  - Гарантируй закрытие `results` после `wg.Wait()`.

7) 07_fan_out_fan_in
- Запуск: `go run ./cmd/07_fan_out_fan_in`
- Цели: параллелизация обработки и объединение результата.
- Упражнения:
  - Добавь случайные задержки в воркеры; оцени межпорядок и скорость.
  - Подсчитай пропускную способность.

8) 08_pipeline
- Запуск: `go run ./cmd/08_pipeline`
- Цели: конвейер стадий (`gen -> square -> sum`).
- Упражнения:
  - Добавь фильтр чётных и дополнительную стадию.
  - Сделай две параллельные `square` и объединяй их.

9) 09_semaphore_limiter
- Запуск: `go run ./cmd/09_semaphore_limiter`
- Цели: ограничение параллелизма через семафор (буфер канал).
- Упражнения:
  - Поиграй `totalTasks` и `maxConcurrent`, сравни с пулом воркеров.

10) 10_interleaving
- Запуск: `go run ./cmd/10_interleaving`
- Цели: интерливинг и добровольная уступка `runtime.Gosched()`.
- Упражнения:
  - Сравни вывод с/без `Gosched()` при `GOMAXPROCS(1)` и `>1`.

11) 11_trace_unbuffered
- Запуск: `go run ./cmd/11_trace_unbuffered -out trace.out && go tool trace trace.out`
- Цели: увидеть блокировку/разблокировку на небуферизованном канале.

## Важные практики

- Закрывает канал отправитель.
- Не отправляй в закрытый канал.
- Для ожидания горутин — `sync.WaitGroup`; для отмены — `context`.
- Долгоживущие горутины должны уметь завершаться: `select { case <-ctx.Done(): return }`.
- Следи за backpressure: не дополняй очереди бесконечно; ограничивай буферы/пул.
- Избегай утечек горутин: всегда есть путь выхода (закрытие каналов, отмена).
- В конкурентных структурах — защищай общий доступ (`sync.Mutex`, `atomic`) или проектируй без шаринга.
- “Не блокирующие” операции делай через `select` с `default`/таймаутом.
- Используй `-race` в дев‑режиме: `go run -race ./cmd/...`, `go test -race ./...`.
- Для координации задач и ошибок смотри `golang.org/x/sync/errgroup`.

## Коротко о профилировании Go кода

1) Benchmark-путь (быстро и удобно):
- CPU/Memory профили из тестов:
  - `go test -bench=. -benchtime=3s -benchmem -cpuprofile=cpu.out -memprofile=mem.out ./...`
  - Открыть: `go tool pprof -http=:0 cpu.out` (интерактивный UI)
- Сравнение до/после оптимизаций — сохраняй несколько профилей.

2) Профилирование работающего сервиса (net/http/pprof):
- Код (добавь в `main` сервиса):
  ```go
  import _ "net/http/pprof"
  import "net/http"

  func init() {
  	go func() { _ = http.ListenAndServe("localhost:6060", nil) }()
  }
  ```
- Сбор CPU профиля на 30с:
  - `go tool pprof -http=:0 http://localhost:6060/debug/pprof/profile?seconds=30`
- Heap профиль:
  - `go tool pprof -http=:0 http://localhost:6060/debug/pprof/heap`
- Горрутины/блокировки:
  - `http://localhost:6060/debug/pprof/goroutine`
  - `http://localhost:6060/debug/pprof/block`

3) Трейс (таймлайн событий):
- Сценарий:
  - `go run ./cmd/11_trace_unbuffered -out trace.out`
  - `go tool trace trace.out`
- Для больших сервисов есть `runtime/trace` аналогично.

4) Диагностика на лету:
- Планировщик:
  - `GODEBUG=schedtrace=100,scheddetail=1 <cmd>` — периодический срез очередей.
- Дамп всех стэков:
  - `kill -QUIT <pid>` — стеки с состояниями горутин (`[chan send]`, `[chan receive]`, `sleep`, `IO wait`).