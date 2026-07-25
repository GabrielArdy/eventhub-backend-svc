package handler

import (
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
)

func errorBody(apiErr apiError) generated.ErrorResponse {
	var body generated.ErrorResponse
	body.Success = false
	body.Error.Code = apiErr.Code
	body.Error.Message = apiErr.Message
	return body
}

func meBody(resp *authv1.GetMeResponse) generated.MeResponse {
	var body generated.MeResponse
	body.Success = true
	body.Data.UserId = &resp.UserId
	body.Data.FullName = &resp.FullName
	body.Data.FirstName = &resp.FirstName
	body.Data.MiddleName = &resp.MiddleName
	body.Data.LastName = &resp.LastName
	body.Data.NameConfirmed = &resp.NameConfirmed
	body.Data.Email = &resp.Email
	body.Data.Role = &resp.Role
	body.Data.AvatarUrl = &resp.AvatarUrl
	body.Data.EmailVerified = &resp.EmailVerified
	if resp.CreatedAt != nil {
		t := resp.CreatedAt.AsTime()
		body.Data.CreatedAt = &t
	}
	if resp.DateOfBirth != nil {
		d := openapi_types.Date{Time: resp.DateOfBirth.AsTime()}
		body.Data.DateOfBirth = &d
	}
	return body
}

// refreshTokenCookie mirrors 11-security-architecture.md §1: opaque
// random token, HttpOnly/Secure/SameSite=Strict, 7-day TTL (FR-AUTH-004).
func refreshTokenCookie(token string, ttl time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}
