// Package bus fans daemon events out to the subscribers of GET /events. A
// publisher never blocks: every subscriber has a bounded buffer, and what
// does not fit is counted and reported to it as a "dropped" event as soon as
// there is room again.
package bus

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// DefaultBuffer is the number of events a subscriber may lag behind.
const DefaultBuffer = 256

// Bus is safe for concurrent use.
type Bus struct {
	mu     sync.Mutex
	subs   map[*subscriber]struct{}
	now    func() time.Time
	buffer int
}

type subscriber struct {
	ch      chan apiv1.Event
	types   []string // empty means every type
	dropped int64
}

// New returns a bus whose subscribers buffer up to buffer events.
func New(now func() time.Time, buffer int) *Bus {
	return &Bus{subs: map[*subscriber]struct{}{}, now: now, buffer: buffer}
}

// Subscribe returns the events of the given types (all when empty) and the
// function that ends the subscription and closes the channel. "dropped"
// events are always delivered.
func (b *Bus) Subscribe(types []string) (<-chan apiv1.Event, func()) {
	sub := &subscriber{ch: make(chan apiv1.Event, b.buffer), types: slices.Clone(types)}
	b.mu.Lock()
	b.subs[sub] = struct{}{}
	b.mu.Unlock()
	var once sync.Once
	cancel := func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			delete(b.subs, sub)
			close(sub.ch)
		})
	}
	return sub.ch, cancel
}

// Publish sends an event to every subscriber of its type. A payload that
// cannot be encoded reaches nobody and counts as dropped for each of them.
func (b *Bus) Publish(eventType string, payload any) {
	data, err := json.Marshal(payload)
	event := apiv1.Event{Type: eventType, Time: b.now().UTC(), Data: data}
	b.mu.Lock()
	defer b.mu.Unlock()
	for sub := range b.subs {
		if !sub.wants(eventType) {
			continue
		}
		if err != nil {
			sub.dropped++
			continue
		}
		b.deliver(sub, event)
	}
}

// deliver reports earlier losses first, so the subscriber learns about the
// gap before it sees newer events.
func (b *Bus) deliver(sub *subscriber, event apiv1.Event) {
	if sub.dropped > 0 {
		data, err := json.Marshal(apiv1.Dropped{Count: sub.dropped})
		if err != nil {
			sub.dropped++
			return
		}
		select {
		case sub.ch <- apiv1.Event{Type: apiv1.EventDropped, Time: event.Time, Data: data}:
			sub.dropped = 0
		default:
			sub.dropped++
			return
		}
	}
	select {
	case sub.ch <- event:
	default:
		sub.dropped++
	}
}

func (s *subscriber) wants(eventType string) bool {
	return len(s.types) == 0 || slices.Contains(s.types, eventType)
}
