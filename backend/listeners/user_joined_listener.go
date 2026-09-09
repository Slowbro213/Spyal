package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type UserJoinedListener struct {
	broadcaster
}

func NewUserJoinedListener() contracts.Listener {
	return &UserJoinedListener{broadcaster{name: events.Userjoinedevent, label: "UserJoinedListener"}}
}
