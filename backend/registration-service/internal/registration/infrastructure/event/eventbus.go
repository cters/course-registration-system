package event

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	regisEvent "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/event"
)

type subEntry struct {
	ch chan regisEvent.RegistrationEvent
}

type bufferedEvent struct {
	ev regisEvent.RegistrationEvent
	ts time.Time
}

type eventBus struct {
	mu   sync.RWMutex
	// userID → (subID → subEntry)
	subs map[int32]map[string]*subEntry
	// userID → ring buffer of recent events (for replay on late subscribe)
	replay map[int32][]bufferedEvent

	nextID atomic.Int64 // monotonic counter for subscription IDs
}

const (
	perSubBuffer    = 10
	replayCapacity  = 10              // max events kept per user
	replayTTL       = 30 * time.Second // drop events older than this
)

func NewEventBus() *eventBus {
	return &eventBus{
		subs:   make(map[int32]map[string]*subEntry),
		replay: make(map[int32][]bufferedEvent),
	}
}

func (eb *eventBus) Subscribe(userID int32) *regisEvent.Subscription {
	id := strconv.FormatInt(eb.nextID.Add(1), 10)
	ch := make(chan regisEvent.RegistrationEvent, perSubBuffer)

	eb.mu.Lock()
	// ── Replay buffered events into the new channel ──
	if buf := eb.replay[userID]; len(buf) > 0 {
		now := time.Now()
		for _, be := range buf {
			if now.Sub(be.ts) <= replayTTL {
				select {
				case ch <- be.ev:
				default:
					// channel full — should not happen (fresh channel)
				}
			}
		}
	}

	if eb.subs[userID] == nil {
		eb.subs[userID] = make(map[string]*subEntry)
	}
	eb.subs[userID][id] = &subEntry{ch: ch}
	eb.mu.Unlock()

	return &regisEvent.Subscription{
		ID:     id,
		Events: ch,
	}
}

func (eb *eventBus) Unsubscribe(userID int32, subID string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	userSubs, ok := eb.subs[userID]
	if !ok {
		return
	}
	if _, ok := userSubs[subID]; ok {
		delete(userSubs, subID)
	}
	if len(userSubs) == 0 {
		delete(eb.subs, userID)
	}
}

func (eb *eventBus) Publish(userID int32, ev regisEvent.RegistrationEvent) {
	now := time.Now()

	eb.mu.Lock()

	// ── Append to replay buffer (ring, capped at replayCapacity) ──
	buf := eb.replay[userID]
	// Evict expired entries first
	fresh := buf[:0]
	for _, be := range buf {
		if now.Sub(be.ts) <= replayTTL {
			fresh = append(fresh, be)
		}
	}
	// If still at capacity, drop oldest
	if len(fresh) >= replayCapacity {
		fresh = fresh[1:]
	}
	eb.replay[userID] = append(fresh, bufferedEvent{ev: ev, ts: now})

	// ── Fan-out to live subscribers ──
	userSubs := eb.subs[userID]
	if len(userSubs) == 0 {
		eb.mu.Unlock()
		return
	}
	channels := make([]chan regisEvent.RegistrationEvent, 0, len(userSubs))
	for _, entry := range userSubs {
		channels = append(channels, entry.ch)
	}
	eb.mu.Unlock()

	for _, ch := range channels {
		select {
		case ch <- ev:
		default:
		}
	}
}
