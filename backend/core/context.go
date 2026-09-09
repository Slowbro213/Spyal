package core

// ContextKey is a dedicated type for the values the auth middleware attaches to
// a request. A bare string key can collide with one set by another package
// sharing the same context.
type ContextKey string

const (
	CtxUserID   ContextKey = "id"
	CtxUsername ContextKey = "username"
)
