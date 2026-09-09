package events

import (
	"spyal/contracts"
)

// VoteCastEvent reports vote progress without revealing who voted for whom.
type VoteCastEvent struct {
	BaseEvent
}

func NewVoteCastEvent(data map[string]any) contracts.Event {
	return &VoteCastEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Votecastevent, data),
		},
	}
}

func (ee *VoteCastEvent) GetName() contracts.EventName {
	return Votecastevent
}

func (ee *VoteCastEvent) Channel() string {
	return ChannelGame
}
