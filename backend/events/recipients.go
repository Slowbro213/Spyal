package events

// recipientsOf reads the "to" list a server-side event was addressed to.
// An empty result means the event goes to everyone in the topic.
func recipientsOf(data map[string]any) []int64 {
	msg, ok := data["msg"].(map[string]any)
	if !ok {
		return nil
	}

	switch to := msg["to"].(type) {
	case []int64:
		return to
	case []any:
		out := make([]int64, 0, len(to))
		for _, v := range to {
			switch n := v.(type) {
			case int64:
				out = append(out, n)
			case float64:
				out = append(out, int64(n))
			}
		}
		return out
	default:
		return nil
	}
}
