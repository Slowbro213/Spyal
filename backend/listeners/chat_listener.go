package listeners

import (
	"spyal/contracts"
	"spyal/events"
)

type ChatListener struct {
	broadcaster
}

func NewChatListener() contracts.Listener {
	return &ChatListener{broadcaster{name: events.Chatevent, label: "ChatListener"}}
}
