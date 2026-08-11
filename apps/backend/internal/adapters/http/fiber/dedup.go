package fiber

import (
	"sync"
	"time"
)

// dedupStore is an in-memory, TTL-bounded set of recently seen webhook
// delivery IDs. Shopify and Meta both deliver webhooks at-least-once and
// explicitly document their delivery ID / message ID fields as the
// intended key for idempotency, so this guards against reprocessing the
// same order-created or button-click event twice.
//
// This only dedupes within a single process: it misses a duplicate that
// lands on a different replica. That's an accepted, low-severity gap for
// now — this service runs as a single instance, and even if it didn't, a
// missed duplicate mostly means an extra WhatsApp text (order-created), or
// two racing button-click handlers both reading "Pending" before either
// tags the order, which is still safe because Shopify's tagsAdd is
// idempotent. Revisit with a shared store (e.g. Redis) only if this
// service is ever run with more than one replica behind a load balancer
// that isn't sticky per webhook source.
type dedupStore struct {
	mu   sync.Mutex
	seen map[string]time.Time
	ttl  time.Duration
}

func newDedupStore(ttl time.Duration) *dedupStore {
	return &dedupStore{
		seen: make(map[string]time.Time),
		ttl:  ttl,
	}
}

// seenBefore reports whether id was already recorded within the TTL
// window, recording it as seen if not. An empty id is never deduplicated,
// since some payloads (e.g. manual test requests) may omit it.
func (d *dedupStore) seenBefore(id string) bool {
	if id == "" {
		return false
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	for seenID, expiresAt := range d.seen {
		if now.After(expiresAt) {
			delete(d.seen, seenID)
		}
	}

	if expiresAt, ok := d.seen[id]; ok && now.Before(expiresAt) {
		return true
	}

	d.seen[id] = now.Add(d.ttl)
	return false
}
