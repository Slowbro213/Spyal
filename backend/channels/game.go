package channels

import (
	"spyal/contracts"
	"spyal/core"
)

type Game struct {
	contracts.Channel
}

// The game channel carries secret role payloads, so connections must prove who
// they are before joining.
func NewGameChannel() contracts.Channel {
	return &Game{
		Channel: core.NewAuthChannel("game"),
	}
}
