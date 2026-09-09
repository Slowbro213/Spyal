package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type VoteStartListener struct {
	broadcaster
}

func NewVoteStartListener() contracts.Listener {
	return &VoteStartListener{broadcaster{name: events.Votestartevent, label: "VoteStartListener"}}
}
