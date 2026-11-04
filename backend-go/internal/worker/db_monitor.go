package worker

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DBMonitor checks the database every few seconds in the background.
//
// If the database goes down, the server does not crash. The monitor logs the change,
// /health reports "degraded", and everything starts working again when the database returns.
//
// Why this cannot deadlock: the loop never holds a lock, every wait is a select that also
// listens for ctx.Done(), and the health flag is an atomic value, so readers never block.
type DBMonitor struct {
	pool     *pgxpool.Pool
	interval time.Duration
	healthy  atomic.Bool
	wg       sync.WaitGroup
}

func NewDBMonitor(pool *pgxpool.Pool, interval time.Duration) *DBMonitor {
	return &DBMonitor{pool: pool, interval: interval}
}

// Start checks the database once, then keeps checking in a goroutine until ctx is cancelled.
func (m *DBMonitor) Start(ctx context.Context) {
	m.check(ctx)

	m.wg.Add(1)
	go m.run(ctx)
}

// Wait blocks until the background goroutine has stopped.
func (m *DBMonitor) Wait() {
	m.wg.Wait()
}

// Healthy reports the result of the latest check.
func (m *DBMonitor) Healthy() bool {
	return m.healthy.Load()
}

func (m *DBMonitor) run(ctx context.Context) {
	defer m.wg.Done()

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("database monitor stopped")
			return
		case <-ticker.C:
			m.check(ctx)
		}
	}
}

func (m *DBMonitor) check(ctx context.Context) {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := m.pool.Ping(pingCtx)
	if ctx.Err() != nil {
		return // shutting down, nothing to report
	}

	nowHealthy := err == nil
	wasHealthy := m.healthy.Swap(nowHealthy)

	// Only log when the state changes, so the log does not fill up.
	switch {
	case nowHealthy && !wasHealthy:
		log.Println("database is reachable")
	case !nowHealthy && wasHealthy:
		log.Printf("database is not reachable: %v", err)
	}
}
