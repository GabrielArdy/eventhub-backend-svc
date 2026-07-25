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
	// TokenKey holds the raw bearer token string — media-service has no
	// gRPC surface for the Gateway to pass user_id to explicitly, so it
	// re-validates the same JWT itself (03-file-upload-service.md); this
	// is the only handler that needs the raw token, not just its claims.
	TokenKey = key{name: "token"}
)
