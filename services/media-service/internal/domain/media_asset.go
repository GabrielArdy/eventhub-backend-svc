// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1).
package domain

import (
	"fmt"
	"slices"
	"time"
)

type MediaAssetID string

// Purpose gates which upload mode applies and which validation rule set is
// enforced (03-file-upload-service.md §4). SVGs are never allowed for any
// purpose — XSS-via-inline-script risk in a format most image sniffers
// treat as "just an image".
type Purpose string

const (
	PurposeAvatar           Purpose = "avatar"
	PurposeEventPoster      Purpose = "event_poster"
	PurposeEventBackground  Purpose = "event_background"
	PurposeIdentityDocument Purpose = "identity_document"
)

// UploadMode decides whether the Gateway/client uploads directly to the
// bucket via a presigned URL, or streams the body through this service for
// server-side thumbnail generation (03-file-upload-service.md §2).
type UploadMode string

const (
	ModePresigned UploadMode = "presigned" // avatar, identity_document, event_background
	ModeProxied   UploadMode = "proxied"   // event_poster only
)

// ValidationRule is this pass's provisional per-purpose limits — no
// product-confirmed numbers exist yet (noted in the plan's judgment
// calls), chosen conservatively and easy to tune later without a schema
// change.
type ValidationRule struct {
	Mode                UploadMode
	AllowedContentTypes []string
	MaxSizeBytes        int64
}

var validationRules = map[Purpose]ValidationRule{
	PurposeAvatar: {
		Mode:                ModePresigned,
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxSizeBytes:        2 << 20, // 2MB
	},
	PurposeEventBackground: {
		Mode:                ModePresigned,
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxSizeBytes:        8 << 20, // 8MB
	},
	PurposeIdentityDocument: {
		Mode:                ModePresigned,
		AllowedContentTypes: []string{"image/jpeg", "image/png", "application/pdf"},
		MaxSizeBytes:        10 << 20, // 10MB
	},
	PurposeEventPoster: {
		Mode:                ModeProxied,
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxSizeBytes:        8 << 20, // 8MB — the proxied-path in-memory read cap
	},
}

var ErrUnknownPurpose = fmt.Errorf("unknown upload purpose")
var ErrContentTypeNotAllowed = fmt.Errorf("content type not allowed for this purpose")
var ErrFileTooLarge = fmt.Errorf("file exceeds this purpose's size limit")
var ErrWrongUploadMode = fmt.Errorf("this purpose does not use the requested upload mode")

// RuleFor returns the validation rule for a purpose, or ErrUnknownPurpose.
func RuleFor(p Purpose) (ValidationRule, error) {
	rule, ok := validationRules[p]
	if !ok {
		return ValidationRule{}, ErrUnknownPurpose
	}
	return rule, nil
}

// Validate checks contentType/size against purpose's rule and that mode
// matches the purpose's designated upload path — SVGs are rejected
// unconditionally since no purpose's allowlist ever includes an SVG
// MIME type.
func Validate(p Purpose, mode UploadMode, contentType string, sizeBytes int64) error {
	rule, err := RuleFor(p)
	if err != nil {
		return err
	}
	if rule.Mode != mode {
		return ErrWrongUploadMode
	}
	if !slices.Contains(rule.AllowedContentTypes, contentType) {
		return ErrContentTypeNotAllowed
	}
	if sizeBytes > rule.MaxSizeBytes {
		return ErrFileTooLarge
	}
	return nil
}

// MediaAsset is the upload ledger row — created once per successful
// upload (presigned: at URL-issuance time, so a client that never
// completes the PUT still leaves a traceable row; proxied: after the
// upload itself succeeds).
type MediaAsset struct {
	ID             MediaAssetID
	UploaderUserID string
	Purpose        Purpose
	ObjectKey      string
	ThumbObjectKey *string
	ContentType    string
	SizeBytes      int64
	CreatedAt      time.Time
}
