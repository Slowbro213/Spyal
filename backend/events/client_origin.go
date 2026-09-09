package events

import "spyal/contracts"

// clientOriginated lists the events a browser is allowed to push over its
// socket. Everything else - roles, round transitions, results - is authored by
// the server, so accepting those from a client would let any player forge a
// round outcome or hand themselves someone else's word.
//
//nolint:gochecknoglobals
var clientOriginated = map[contracts.EventName]bool{
	Chatevent: true,
	Echoevent: true,
}

func IsClientOriginated(name contracts.EventName) bool {
	return clientOriginated[name]
}
