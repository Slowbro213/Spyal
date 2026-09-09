package contracts

type ShouldBroadcast interface {
	Channel() string
	Topic() string
}

// Targeted narrows a broadcast to specific users within the topic. Returning an
// empty slice means "everyone in the topic"; anything else restricts delivery to
// the listed user IDs. Secret role payloads rely on this.
type Targeted interface {
	ShouldBroadcast
	Recipients() []int64
}
