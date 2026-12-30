package event_test

import (
	"testing"
	"time"

	"github.com/hatappi/gomodoro/internal/core/event"
)

const waitTimeout = 5 * time.Second

func tick(count int) event.PomodoroEvent {
	return event.PomodoroEvent{
		BaseEvent:  event.BaseEvent{Type: event.PomodoroTick},
		PhaseCount: count,
	}
}

func receive(t *testing.T, ch <-chan interface{}) event.PomodoroEvent {
	t.Helper()

	select {
	case e := <-ch:
		ev, ok := e.(event.PomodoroEvent)
		if !ok {
			t.Fatalf("got %T, want PomodoroEvent", e)
		}

		return ev
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for an event")

		return event.PomodoroEvent{}
	}
}

func TestInMemoryBus_DeliversInOrderWithoutBlockingPublisher(t *testing.T) {
	t.Parallel()

	const count = 1000

	bus := event.NewInMemoryBus()

	ch, unsubscribe := bus.SubscribeChannel([]event.EventType{event.PomodoroTick})
	defer unsubscribe()

	// Nothing reads from ch yet, so this would hang if Publish waited for subscribers.
	for i := range count {
		bus.Publish(tick(i))
	}

	for i := range count {
		if got := receive(t, ch).PhaseCount; got != i {
			t.Fatalf("event %d: got %d", i, got)
		}
	}
}

func TestInMemoryBus_DeliversOnlySubscribedTypes(t *testing.T) {
	t.Parallel()

	bus := event.NewInMemoryBus()

	ch, unsubscribe := bus.SubscribeChannel([]event.EventType{event.PomodoroTick})
	defer unsubscribe()

	bus.Publish(event.TaskEvent{BaseEvent: event.BaseEvent{Type: event.TaskCreated}})
	bus.Publish(tick(1))

	if got := receive(t, ch).PhaseCount; got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestInMemoryBus_UnsubscribeWhilePublishing(t *testing.T) {
	t.Parallel()

	bus := event.NewInMemoryBus()

	for i := range 1000 {
		ch, unsubscribe := bus.SubscribeChannel(event.AllEventTypes)

		go bus.Publish(tick(i))
		unsubscribe()
		unsubscribe()

		timeout := time.After(waitTimeout)

		for open := true; open; {
			select {
			case _, open = <-ch:
			case <-timeout:
				t.Fatal("channel was not closed after unsubscribe")
			}
		}
	}
}
