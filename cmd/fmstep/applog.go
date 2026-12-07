package main

// applog.go (0.13.1): the app's log never holds the app up. app.log is a
// file on the SD card, and a write there can stall for over a second while
// the card is busy (a MIXTAPE take starting, a session save). On 7 Dec 2026
// that stall stopped the screen loop in a.log for 1.6 s and the supervisor
// restarted FM-STEP (FREEZE, heartbeat_timeout). Lines now go to a queue and
// a writer of their own; if the card falls far behind, lines are dropped and
// counted (LOG_DROPPED) rather than the app waiting.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type asyncLog struct {
	ch      chan string
	dropped atomic.Int64
	once    sync.Once
	out     io.Writer
	done    chan struct{}
	flushed chan chan struct{}
}

var applog = &asyncLog{ch: make(chan string, 8192), out: os.Stdout, flushed: make(chan chan struct{})}

func (l *asyncLog) start() {
	l.once.Do(func() {
		go func() {
			w := bufio.NewWriterSize(l.out, 32<<10)
			for {
				select {
				case s := <-l.ch:
					w.WriteString(s)
					for more := true; more; { // take what's waiting in one write
						select {
						case s = <-l.ch:
							w.WriteString(s)
						default:
							more = false
						}
					}
					if n := l.dropped.Swap(0); n > 0 {
						fmt.Fprintf(w, "%s LOG_DROPPED %d (the card was busy)\n", time.Now().UTC().Format("15:04:05.000"), n)
					}
					w.Flush()
				case ack := <-l.flushed:
					for more := true; more; {
						select {
						case s := <-l.ch:
							w.WriteString(s)
						default:
							more = false
						}
					}
					w.Flush()
					close(ack)
				}
			}
		}()
	})
}

func (l *asyncLog) line(s string) {
	l.start()
	select {
	case l.ch <- s:
	default:
		l.dropped.Add(1)
	}
}

// flush: wait (up to d) for what's queued to reach the card, before exiting
func (l *asyncLog) flush(d time.Duration) {
	l.start()
	ack := make(chan struct{})
	select {
	case l.flushed <- ack:
	case <-time.After(d):
		return
	}
	select {
	case <-ack:
	case <-time.After(d):
	}
}
