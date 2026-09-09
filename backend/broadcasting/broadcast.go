package broadcasting

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"spyal/channels"
	"spyal/contracts"
	"spyal/core"
	"time"

	"go.uber.org/zap"
)

const broadcastTimeout = 10 * time.Second

// Broadcast delivers an event to the connections joined to the event's topic.
// Events that also implement contracts.Targeted are delivered only to the user
// IDs they name, which is how a player receives a word nobody else can read.
func Broadcast(e contracts.Event) error {
	b, ok := e.(contracts.ShouldBroadcast)
	if !ok {
		return errors.New("event not broadcastable")
	}

	chann := channels.Channels[b.Channel()]
	if chann == nil {
		return errors.New("unknown channel " + b.Channel())
	}

	topic := b.Topic()
	if topic == "" {
		return errors.New("event has no topic; refusing to broadcast to every room")
	}

	var recipients []int64
	if t, ok := e.(contracts.Targeted); ok {
		recipients = t.Recipients()
	}

	payload, err := json.Marshal(e.GetData())
	if err != nil {
		return err
	}

	for _, sub := range chann.Subscribers(topic) {
		if len(recipients) > 0 && !slices.Contains(recipients, sub.UserID) {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), broadcastTimeout)
		err := sub.Conn.Write(ctx, payload)
		cancel()
		if err != nil {
			core.Logger.Error("Error broadcasting event ", zap.Error(err))
		}
	}

	return nil
}
