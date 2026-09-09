package events

// Channel names that events are published on. Kept as constants so a typo in
// one event cannot silently route it to a channel nobody is listening on.
const (
	ChannelGame = "game"
	ChannelEcho = "echo"
)
