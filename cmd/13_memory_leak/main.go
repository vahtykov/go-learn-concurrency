package main

import (
	"flag"
	"fmt"
	"runtime"
	"time"
)

// Демонстрация: удержание ссылок мешает GC освободить память
var retained [][]byte // держим ссылки, чтобы предотвратить GC

func printMem(tag string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("%s: Alloc=%.2fMB HeapInuse=%.2fMB NumGC=%d\n", tag, float64(m.Alloc)/1e6, float64(m.HeapInuse)/1e6, m.NumGC)
}

// Утечка через удержание ссылок в слайсе: память не освобождается GC
func modeRetain() {
	printMem("start")
	for i := 0; i < 50; i++ {
        b := make([]byte, 1<<20) // 1MB
        // Заполним буфер, чтобы исключить ленивые аллокации
		for j := range b {
			b[j] = byte(j)
		}
        retained = append(retained, b) // держим ссылку -> утечка
		time.Sleep(20 * time.Millisecond)
		if (i+1)%10 == 0 {
			printMem(fmt.Sprintf("after %dMB", (i+1)))
		}
	}
    // Исправление (раскомментируй): сбросить ссылки и вызвать GC
    // retained = nil
    // runtime.GC()
	printMem("end")
}

// Анти-паттерн: time.Tick нельзя остановить (риск утечки таймеров).
// Правильнее использовать NewTicker + Stop.
func modeTick() {
    printMem("start")
    bad := time.Tick(10 * time.Millisecond) // нельзя остановить
    good := time.NewTicker(10 * time.Millisecond)
	defer good.Stop()

	deadline := time.Now().Add(500 * time.Millisecond)
	allocCount := 0
	for time.Now().Before(deadline) {
		select {
        case <-bad: // будет тикать и после выхода; в долгоживущем коде — риск утечки
			_ = make([]byte, 256*1024)
			allocCount++
		case <-good.C:
			_ = make([]byte, 256*1024)
			allocCount++
		}
	}
	printMem(fmt.Sprintf("end (allocs=%d)", allocCount))
}

func main() {
	mode := flag.String("mode", "retain", "mode: retain | tick")
	flag.Parse()

	switch *mode {
	case "retain":
		modeRetain()
	case "tick":
		modeTick()
	default:
		fmt.Println("unknown mode")
	}
}


