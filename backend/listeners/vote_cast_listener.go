package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type VoteCastListener struct {
	broadcaster
}

func NewVoteCastListener() contracts.Listener {
	return &VoteCastListener{broadcaster{name: events.Votecastevent, label: "VoteCastListener"}}
}
