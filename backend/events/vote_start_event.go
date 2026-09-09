package events

import (
	"spyal/contracts"
)

// VoteStartEvent moves the room from discussion into simultaneous voting.
type VoteStartEvent struct {
	BaseEvent
}

func NewVoteStartEvent(data map[string]any) contracts.Event {
	return &VoteStartEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Votestartevent, data),
		},
	}
}

func (ee *VoteStartEvent) GetName() contracts.EventName {
	return Votestartevent
}

func (ee *VoteStartEvent) Channel() string {
	return ChannelGame
}
