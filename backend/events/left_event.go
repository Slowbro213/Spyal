package events

import (
	"spyal/contracts"
)

type LeftEvent struct {
	BaseEvent
}

func NewLeftEvent(data map[string]any) contracts.Event {
	return &LeftEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Leftevent, data),
		},
	}
}

func (ee *LeftEvent) GetName() contracts.EventName {
	return Leftevent
}

func (ee *LeftEvent) Channel() string {
	return ChannelGame
}
