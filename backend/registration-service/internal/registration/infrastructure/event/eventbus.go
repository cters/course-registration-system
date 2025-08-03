package event

import (
	"sync"

	regisEvent "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/event"
)

type eventBus struct {
	mu       sync.RWMutex
	channels map[int32]chan regisEvent.RegistrationEvent // userID -> chan
}

func NewEventBus() *eventBus {
	return &eventBus{channels: make(map[int32]chan regisEvent.RegistrationEvent)}
}

func (eb *eventBus) GetChannel(userID int32) chan regisEvent.RegistrationEvent {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	if ch, ok := eb.channels[userID]; ok {
		return ch
	}
	ch := make(chan regisEvent.RegistrationEvent, 10)
	eb.channels[userID] = ch
	return ch
}

func (eb *eventBus) RemoveChannel(userID int32) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	delete(eb.channels, userID)
}
