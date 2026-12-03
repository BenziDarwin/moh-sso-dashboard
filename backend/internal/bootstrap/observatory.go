package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"

	migrate "github.com/moh-sso-dashboard/internal/migrate"
)

// The pool remains shared with repositories throughout outages. Readiness is
// published only after a successful connection and completed migrations.
type observatoryMonitor struct {
	ready  atomic.Bool
	cancel context.CancelFunc
	done   chan struct{}
}

func (m *observatoryMonitor) Ready() bool { return m.ready.Load() }
func (m *observatoryMonitor) Close()      { m.cancel(); <-m.done }

func startObservatoryMonitor(parent context.Context, interval time.Duration,
	ping func(context.Context) error, initialize func(context.Context) error, refresh ...func(context.Context) error) *observatoryMonitor {
	ctx, cancel := context.WithCancel(parent)
	monitor := &observatoryMonitor{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(monitor.done)
		defer monitor.ready.Store(false)
		initialized := false
		first := true
		for {
			if ctx.Err() != nil {
				return
			}
			checkCtx, stopCheck := context.WithTimeout(ctx, 3*time.Second)
			err := ping(checkCtx)
			stopCheck()
			phase := "connection"
			if err == nil && !initialized {
				phase = "migrations"
				initCtx, stopInit := context.WithTimeout(ctx, 30*time.Second)
				err = initialize(initCtx)
				stopInit()
				initialized = err == nil
			}
			if err == nil && initialized && len(refresh) > 0 {
				phase = "geography replication"
				syncCtx, stopSync := context.WithTimeout(ctx, 30*time.Second)
				err = refresh[0](syncCtx)
				stopSync()
			}
			if err != nil {
				initialized = false
			}
			available := err == nil && ctx.Err() == nil
			changed := monitor.ready.Swap(available) != available
			if first || changed {
				if available {
					log.Info().Msg("Observatory is available; surveillance requests are enabled")
				} else {
					// Database errors may contain connection metadata. Report only the phase.
					log.Warn().Str("phase", phase).Msg("Observatory unavailable; portal remains available and connection will retry")
				}
			}
			first = false
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
	return monitor
}

// observatoryDiagnoser explains a failed Observatory migration: which version is
// left dirty and which keys the existing tables lack. The monitor retries every
// interval, so a finding is logged once, and again only when it changes.
type observatoryDiagnoser struct {
	last string
}

func (d *observatoryDiagnoser) report(ctx context.Context, conn *sql.DB, schema string) {
	// The migration may have failed on its deadline; inspect with a fresh one.
	checkCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	found, err := migrate.DiagnoseObservatory(checkCtx, conn, schema)
	if err != nil || !found.Problem() {
		return // the monitor already logs the failed phase
	}
	key := fmt.Sprint(found)
	if key == d.last {
		return
	}
	d.last = key
	// Only version numbers and table/key names: no connection metadata.
	log.Error().Str("schema", schema).Int64("migration_version", found.Version).Bool("dirty", found.Dirty).
		Strs("missing_keys", found.MissingKeys).
		Msg("Observatory migrations cannot proceed; see the recovery steps in docs/surveillance-database.md")
}
