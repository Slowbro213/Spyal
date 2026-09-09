package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type GameListener struct {
	broadcaster
}

func NewGameListener() contracts.Listener {
	return &GameListener{broadcaster{name: events.Gameevent, label: "GameListener"}}
}
