// Package event provides event types and event handling mechanisms
package event

// EventInfo defines the interface for event information that can be published.
//
//nolint:revive
type EventInfo interface {
	GetEventType() EventType
}

// EventBus is an interface for event publishing and subscription.
//
//nolint:revive
type EventBus interface {
	// Publish sends an event to all subscribers of that event type.
	// It never waits for a subscriber to receive the event.
	Publish(event EventInfo)

	// SubscribeChannel subscribes to multiple event types.
	// It returns a channel that receives events in the order they were published, and an unsubscribe function.
	// The unsubscribe function closes the channel and is safe to call more than once.
	SubscribeChannel(eventTypes []EventType) (<-chan interface{}, func())
}
