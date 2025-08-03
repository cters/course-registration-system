package event

type EventBus interface {
	GetChannel(userID int32) chan RegistrationEvent
	RemoveChannel(userID int32)
}
