package domain

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// fontSizeStyle is the only inline style value ever allowed through —
// e.g. "font-size: 14px" or "font-size:1.2em" — nothing else.
var fontSizeStyle = regexp.MustCompile(`^\s*font-size\s*:\s*[0-9]+(\.[0-9]+)?(px|em|rem|%)\s*;?\s*$`)

// descriptionPolicy is the narrow rich-text allowlist for event
// descriptions (01-backend-enhance.md Item 3b) — organizer-authored HTML,
// never trusted as-is regardless of what the frontend already sanitized.
// span is restricted to a font-size inline style; everything else is a
// plain structural/inline formatting tag with no attributes at all.
var descriptionPolicy = newDescriptionPolicy()

func newDescriptionPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("b", "i", "u", "strong", "em", "ol", "ul", "li", "code", "pre")
	p.AllowAttrs("style").Matching(fontSizeStyle).OnElements("span")
	p.AllowElements("span")
	return p
}

// SanitizeDescription strips everything outside descriptionPolicy's
// allowlist. Called by CreateEventUseCase/UpdateEventUseCase before
// persisting — the frontend's own sanitization is never trusted.
func SanitizeDescription(html string) string {
	return descriptionPolicy.Sanitize(html)
}
