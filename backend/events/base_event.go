package events

import "spyal/contracts"

type BaseEvent struct {
	Name contracts.EventName
	Data map[string]any
}

func NewBaseEvent(data map[string]any) contracts.Event {
	return &BaseEvent{
		Data: data,
	}
}

func (e *BaseEvent) GetName() contracts.EventName {
	return Baseevent
}

func (e *BaseEvent) GetData() map[string]any {
	return e.Data
}

// Topic locates the room this event belongs to. Client-originated events carry
// the topic at the top level (the socket server stamps it on), while
// server-originated events wrap their payload under "msg", so check both.
func (e *BaseEvent) Topic() string {
	if v, ok := e.Data["topic"].(string); ok && v != "" {
		return v
	}
	if msg, ok := e.Data["msg"].(map[string]any); ok {
		if v, ok := msg["topic"].(string); ok {
			return v
		}
	}
	return ""
}

// wrap builds the {type, msg} envelope the browser client expects, keeping the
// topic reachable at the top level for routing.
func wrap(name contracts.EventName, data map[string]any) map[string]any {
	envelope := map[string]any{
		"type": name,
		"msg":  data,
	}
	if topic, ok := data["topic"].(string); ok {
		envelope["topic"] = topic
	}
	return envelope
}
