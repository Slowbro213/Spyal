package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type RoundStartListener struct {
	broadcaster
}

func NewRoundStartListener() contracts.Listener {
	return &RoundStartListener{broadcaster{name: events.Roundstartevent, label: "RoundStartListener"}}
}
