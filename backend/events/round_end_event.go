package events

import (
	"spyal/contracts"
)

// RoundEndEvent reveals the words, the spies and the updated scores.
type RoundEndEvent struct {
	BaseEvent
}

func NewRoundEndEvent(data map[string]any) contracts.Event {
	return &RoundEndEvent{
		BaseEvent: BaseEvent{
			Data: wrap(Roundendevent, data),
		},
	}
}

func (ee *RoundEndEvent) GetName() contracts.EventName {
	return Roundendevent
}

func (ee *RoundEndEvent) Channel() string {
	return ChannelGame
}
