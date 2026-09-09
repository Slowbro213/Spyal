package events

import (
	"spyal/contracts"
)

type GameEndEvent struct {
	BaseEvent
}

func NewGameEndEvent(data map[string]any) contracts.Event {
	return &GameEndEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Gameendevent, data),
		},
	}
}

func (ee *GameEndEvent) GetName() contracts.EventName {
	return Gameendevent
}

func (ee *GameEndEvent) Channel() string {
	return ChannelGame
}
