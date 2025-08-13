# Tasks Part 2: Goroutine leaks, Memory leaks, Backpressure

Ниже — упражнения «разбор — правка — эксперимент» с наглядными примерами.

## 12) Утечки горутин (goroutine leaks)
Проблема: горутина блокируется (например, на chan send/recv) и не имеет пути завершения.

Запуск (утечка):
```bash
go run ./cmd/12_goroutine_leak -mode=leak
```
Запуск (фикс):
```bash
go run ./cmd/12_goroutine_leak -mode=fix
```
Смотри: runtime.NumGoroutine(), дамп стэков (kill -QUIT <pid>), GODEBUG=schedtrace=100,scheddetail=1.
Задания:
- Увеличь число «протекающих» горутин, посмотри рост NumGoroutine.
- Останови их через context и select { case <-ctx.Done(): return }.
- Смоделируй: продьюсер пишет в канал, а консьюмер завершился. Корректно останови продьюсера.

## 13) Утечки памяти (memory leaks)
Проблемы: удержание ссылок (slice/map) на большие объекты; time.Tick; горутины с замыканиями.

Запуски:
```bash
# удержание ссылок — увидишь рост памяти
go run ./cmd/13_memory_leak -mode=retain

# сравнение Tick vs NewTicker+Stop
go run ./cmd/13_memory_leak -mode=tick
```
Смотри Alloc, HeapInuse. Профиль: go tool pprof -http=:0 mem.out (собери через бенч/pprof).
Задания:
- Увеличь размер/число аллокаций; измерь с -benchmem.
- Реализуй fix: освободи ссылки (обнуление элементов/сброс мапы) или используй sync.Pool.

## 14) Backpressure (контроль скорости продьюсеров)
Продьюсеры быстрее консьюмеров — растут очереди/блокировки/латентность.

Запуски:
```bash
# наивно: продьюсер блокируется при полном канале
go run ./cmd/14_backpressure -mode=naive

# сброс при заполнении (drop)
go run ./cmd/14_backpressure -mode=drop

# таймаут отправки
go run ./cmd/14_backpressure -mode=timeout

# семафор: ограничение параллелизма продьюсеров
go run ./cmd/14_backpressure -mode=semaphore
```
Смотри счётчики: produced/consumed/dropped. При naive увидишь блокировки и задержки.
Задания:
- Подбери размеры буфера и скорости — сравни метрики.
- Добавь отмену по context и корректное завершение всех ролей.
- Реализуй комбинированное ограничение: семафор у продьюсера и у консьюмера.

---
Диагностика/профилирование (кратко):
- Планировщик: GODEBUG=schedtrace=100,scheddetail=1 <cmd>
- Дамп стэков: kill -QUIT <pid>
- CPU/Heap: go test -bench=. -benchtime=3s -benchmem -cpuprofile=cpu.out -memprofile=mem.out ./... → go tool pprof -http=:0 cpu.out
- Trace: runtime/trace → go tool trace trace.out
