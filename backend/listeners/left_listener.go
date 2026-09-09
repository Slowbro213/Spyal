package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type LeftListener struct {
	broadcaster
}

func NewLeftListener() contracts.Listener {
	return &LeftListener{broadcaster{name: events.Leftevent, label: "LeftListener"}}
}
