// Package reqctx holds the shared context-key type for values threaded
// from Gateway middleware into handlers (e.g. the authenticated user's
// ID) — a single exported key so the middleware and handler packages
// never disagree on identity, which an unexported per-package type would
// silently fail to catch (context.WithValue keys compare by type+value).
package reqctx

type key struct{ name string }

var (
	UserIDKey = key{name: "user_id"}
	RoleKey   = key{name: "role"}
	OrgIDKey  = key{name: "org_id"}
)
