package events

import (
	"spyal/contracts"
)

// RoundStartEvent announces to the whole room that discussion has begun.
// It deliberately carries no words - those go out privately as RoleEvents.
type RoundStartEvent struct {
	BaseEvent
}

func NewRoundStartEvent(data map[string]any) contracts.Event {
	return &RoundStartEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Roundstartevent, data),
		},
	}
}

func (ee *RoundStartEvent) GetName() contracts.EventName {
	return Roundstartevent
}

func (ee *RoundStartEvent) Channel() string {
	return ChannelGame
}
