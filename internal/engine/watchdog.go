package engine

import (
	"context"
	"sync"
	"time"

	"app/internal/logger"
)

// Watchdog 任务看门狗
type Watchdog struct {
	log      logger.Logger
	timeout  time.Duration
	lastBeat time.Time
	mu       sync.Mutex
	stop     context.CancelFunc
}

func NewWatchdog(log logger.Logger, timeoutSeconds int) *Watchdog {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 60
	}
	return &Watchdog{
		log:      log,
		timeout:  time.Duration(timeoutSeconds) * time.Second,
		lastBeat: time.Now(),
	}
}

func (w *Watchdog) Start(onHang func()) {
	ctx, cancel := context.WithCancel(context.Background())
	w.stop = cancel
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				w.mu.Lock()
				elapsed := time.Since(w.lastBeat)
				w.mu.Unlock()
				if elapsed > w.timeout {
					w.log.Error("watchdog detected hang", "elapsed", elapsed.String())
					if onHang != nil {
						onHang()
					}
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (w *Watchdog) Stop() {
	if w.stop != nil {
		w.stop()
	}
}

func (w *Watchdog) Beat() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lastBeat = time.Now()
}
