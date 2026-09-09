package channels

import (
	"spyal/contracts"
	"spyal/core"
)

type Echo struct {
	contracts.Channel
}

func NewEchoChannel() contracts.Channel {
	return &Echo{
		Channel: core.NewChannel("echo"),
	}
}
