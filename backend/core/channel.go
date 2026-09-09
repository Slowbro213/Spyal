package core

import (
	"net/http"
	"spyal/auth"
	"spyal/contracts"
	"sync"
)

type topic struct {
	subscribers map[int]contracts.Subscriber
	count       int
	mu          sync.RWMutex
}

type Channel struct {
	name        string
	requireAuth bool
	topics      map[string]*topic
	mu          sync.RWMutex
}

// NewChannel creates an open channel that anyone may join.
func NewChannel(name string) contracts.Channel {
	return &Channel{
		name:   name,
		topics: make(map[string]*topic),
	}
}

// NewAuthChannel creates a channel that only joins connections carrying a valid
// auth cookie, and remembers which user each connection belongs to.
func NewAuthChannel(name string) contracts.Channel {
	return &Channel{
		name:        name,
		requireAuth: true,
		topics:      make(map[string]*topic),
	}
}

func (c *Channel) Name() string { return c.name }

func (c *Channel) Join(wsc contracts.WSConnection, top string, r *http.Request) bool {
	sub := contracts.Subscriber{Conn: wsc}

	if c.requireAuth {
		id, username, ok := Identify(r)
		if !ok {
			return false
		}
		sub.UserID = id
		sub.Username = username
	}

	c.mu.Lock()
	t, ok := c.topics[top]
	if !ok {
		t = &topic{subscribers: make(map[int]contracts.Subscriber)}
		c.topics[top] = t
	}
	c.mu.Unlock()

	t.mu.Lock()
	id := t.count
	t.subscribers[id] = sub
	t.count++
	t.mu.Unlock()

	return true
}

func (c *Channel) Leave(wsc contracts.WSConnection, top string) bool {
	c.mu.RLock()
	t, ok := c.topics[top]
	c.mu.RUnlock()
	if !ok {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	for id, sub := range t.subscribers {
		if sub.Conn == wsc {
			delete(t.subscribers, id)
			return true
		}
	}
	return false
}

func (c *Channel) Subscribers(top string) []contracts.Subscriber {
	c.mu.RLock()
	t, ok := c.topics[top]
	c.mu.RUnlock()
	if !ok {
		return nil
	}

	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]contracts.Subscriber, 0, len(t.subscribers))
	for _, sub := range t.subscribers {
		out = append(out, sub)
	}
	return out
}

// Identify pulls the user out of the auth cookie on the websocket handshake.
// The handshake is a normal HTTP request, so the same cookie the SPA already
// holds authenticates the socket.
func Identify(r *http.Request) (int64, string, bool) {
	c, err := r.Cookie("auth")
	if err != nil || c.Value == "" {
		return 0, "", false
	}
	id, username, ok := auth.VerifyToken(c.Value)
	if !ok {
		return 0, "", false
	}
	return int64(id), username, true
}
