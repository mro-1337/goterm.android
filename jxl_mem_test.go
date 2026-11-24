package main

import (
	"os"
	"runtime"
	"testing"
)

func TestJXLNoLeak(t *testing.T) {
	data, _ := os.ReadFile("testdata/jxl_doom_d2.jxl")
	var m runtime.MemStats
	decodeJXL(data)
	runtime.GC()
	runtime.ReadMemStats(&m)
	base := m.HeapAlloc
	for i := 0; i < 300; i++ {
		if _, err := decodeJXL(data); err != nil {
			t.Fatal(err)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&m)
	t.Logf("heap before %d KB, after 300 frames %d KB, sys %d MB, goroutines %d", base>>10, m.HeapAlloc>>10, m.Sys>>20, runtime.NumGoroutine())
	if m.HeapAlloc > base+32<<20 {
		t.Errorf("heap grew by %d MB", (m.HeapAlloc-base)>>20)
	}
}
