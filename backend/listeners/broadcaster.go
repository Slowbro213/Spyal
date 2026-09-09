package listeners

import (
	"spyal/broadcasting"
	"spyal/contracts"
	"spyal/core"
)

// broadcaster is the shared body of every listener whose only job is to fan an
// event out to the room it belongs to. Listeners that need extra work embed it
// and override Handle.
type broadcaster struct {
	name  contracts.EventName
	label string
}

func (b broadcaster) GetEventName() contracts.EventName {
	return b.name
}

func (b broadcaster) Handle(e contracts.Event) {
	if err := broadcasting.Broadcast(e); err != nil {
		core.Logger.Warn(b.label + ": failed to broadcast: " + err.Error())
	}
}
