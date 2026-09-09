package events

import (
	"spyal/contracts"
)

// RoleEvent hands a single player their word and tells them whether they are
// the spy. It is addressed to one user so the rest of the room never sees it.
type RoleEvent struct {
	BaseEvent
}

func NewRoleEvent(data map[string]any) contracts.Event {
	return &RoleEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Roleevent, data),
		},
	}
}

func (ee *RoleEvent) GetName() contracts.EventName {
	return Roleevent
}

func (ee *RoleEvent) Channel() string {
	return ChannelGame
}

func (ee *RoleEvent) Recipients() []int64 {
	return recipientsOf(ee.Data)
}
