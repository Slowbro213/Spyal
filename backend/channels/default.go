package channels

import (
	"spyal/contracts"
	"spyal/core"
)

type Default struct {
	contracts.Channel
}

func NewDefaultChannel() contracts.Channel {
	return &Default{
		Channel: core.NewChannel("default"),
	}
}
