package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type EchoListener struct {
	broadcaster
}

func NewEchoListener() contracts.Listener {
	return &EchoListener{broadcaster{name: events.Echoevent, label: "EchoListener"}}
}
