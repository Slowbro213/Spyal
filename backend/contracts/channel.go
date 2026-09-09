package contracts

import "net/http"

// Subscriber is a websocket connection together with the identity of the user
// behind it. Knowing who is on the other end is what lets the game hand a
// player their own secret word without the rest of the room seeing it.
type Subscriber struct {
	Conn     WSConnection
	UserID   int64
	Username string
}

type Channel interface {
	Name() string
	Join(WSConnection, string, *http.Request) bool
	Leave(WSConnection, string) bool
	// Subscribers returns everyone currently joined to a single topic.
	Subscribers(topic string) []Subscriber
}
