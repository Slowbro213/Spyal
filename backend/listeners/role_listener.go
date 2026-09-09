package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type RoleListener struct {
	broadcaster
}

func NewRoleListener() contracts.Listener {
	return &RoleListener{broadcaster{name: events.Roleevent, label: "RoleListener"}}
}
