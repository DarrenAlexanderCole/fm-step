package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFreezeRecorder(t *testing.T) {
	var mu sync.Mutex
	var got []string
	logf := func(f string, x ...any) { mu.Lock(); got = append(got, fmt.Sprintf(f, x...)); mu.Unlock() }
	var w freezeWatch
	w.start(logf)
	time.Sleep(2 * time.Second) // the UI loop "stuck"
	w.tick()
	time.Sleep(400 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(got, "\n")
	if !strings.Contains(all, "FREEZE ms=") || !strings.Contains(all, "FREEZE_END ms=") {
		t.Fatalf("log: %q", all)
	}
}
