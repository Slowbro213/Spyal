package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type GameEndListener struct {
	broadcaster
}

func NewGameEndListener() contracts.Listener {
	return &GameEndListener{broadcaster{name: events.Gameendevent, label: "GameEndListener"}}
}
