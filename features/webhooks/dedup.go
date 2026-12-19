package webhooks

import (
	"context"
	"errors"
	"sync"
	"time"
)

// MemoryDeduplicator tracks message keys within one process.
type MemoryDeduplicator struct {
	mu          sync.Mutex
	messages    map[MessageKey]time.Time
	retention   time.Duration
	nextCleanup time.Time
}

// NewMemoryDeduplicator retains completed IDs for retention, or 24 hours when
// retention is nonpositive. A process restart clears the store.
func NewMemoryDeduplicator(retention time.Duration) *MemoryDeduplicator {
	if retention <= 0 {
		retention = 24 * time.Hour
	}

	return &MemoryDeduplicator{
		messages:  make(map[MessageKey]time.Time),
		retention: retention,
	}
}

// Do reserves an ID while its callback is running and retains it on success.
func (d *MemoryDeduplicator) Do(ctx context.Context, key MessageKey, process func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	now := time.Now()
	d.mu.Lock()
	d.cleanup(now)

	expiry, exists := d.messages[key]
	if exists && (expiry.IsZero() || now.Before(expiry)) {
		d.mu.Unlock()
		if expiry.IsZero() {
			return errors.New("waha webhooks: event is already being processed")
		}

		return nil
	}

	d.messages[key] = time.Time{}
	d.mu.Unlock()

	completed := false
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()

		if completed {
			d.messages[key] = time.Now().Add(d.retention)
		} else {
			delete(d.messages, key)
		}
	}()

	if err := process(); err != nil {
		return err
	}

	completed = true

	return nil
}

func (d *MemoryDeduplicator) cleanup(now time.Time) {
	if now.Before(d.nextCleanup) {
		return
	}

	for key, expiry := range d.messages {
		if !expiry.IsZero() && !now.Before(expiry) {
			delete(d.messages, key)
		}
	}

	d.nextCleanup = now.Add(min(d.retention, time.Minute))
}
