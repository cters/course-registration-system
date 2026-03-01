package event

type Subscription struct {
	ID     string                    // unique subscription ID
	Events <-chan RegistrationEvent  // read-only channel for the subscriber
}

type EventBus interface {
	Subscribe(userID int32) *Subscription

	Unsubscribe(userID int32, subID string)

	Publish(userID int32, ev RegistrationEvent)
}
