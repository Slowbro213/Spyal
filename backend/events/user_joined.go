package events

import (
	"spyal/contracts"
)

type UserJoinedEvent struct {
	BaseEvent
}

func NewUserJoinedEvent(data map[string]any) contracts.Event {
	return &UserJoinedEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Userjoinedevent, data),
		},
	}
}

func (ee *UserJoinedEvent) GetName() contracts.EventName {
	return Userjoinedevent
}

func (ee *UserJoinedEvent) Channel() string {
	return ChannelGame
}
