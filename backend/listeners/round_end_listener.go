package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type RoundEndListener struct {
	broadcaster
}

func NewRoundEndListener() contracts.Listener {
	return &RoundEndListener{broadcaster{name: events.Roundendevent, label: "RoundEndListener"}}
}
