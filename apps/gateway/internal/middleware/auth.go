// Package middleware holds Gateway-wide Echo/strict-handler middleware:
// auth, rate-limit, request-id, OpenAPI validation
// (06-monorepo-structure.md §3.1).
package middleware

import (
	"context"
	"crypto/rsa"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/pkg/httpmiddleware"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

// bearerProtectedOperations mirrors each endpoint's `security` block in
// api/gateway/openapi.yaml — RegisterUser/Login/etc. carry `security: []`
// and are intentionally excluded (08-api-design.md §Endpoint Catalog).
var bearerProtectedOperations = map[string]bool{
	"ApplyOrganizer":              true,
	"GetMe":                       true,
	"UpdateMe":                    true,
	"CreateEvent":                 true,
	"ListEvents":                  true,
	"GetEvent":                    true,
	"UpdateEvent":                 true,
	"SetEventLayout":              true,
	"SetFeeBearer":                true,
	"AddTicketType":               true,
	"UpdateTicketType":            true,
	"PublishEvent":                true,
	"CancelEvent":                 true,
	"CreateOrder":                 true,
	"GetOrder":                    true,
	"InitiatePayment":             true,
	"GetPayment":                  true,
	"ListMyTickets":               true,
	"GetTicket":                   true,
	"ValidateTicket":              true,
	"GetEventReport":              true,
	"GetPlatformStats":            true,
	"ApproveOrganizerApplication": true,
	"RejectOrganizerApplication":  true,
	"UnlockAccount":               true,
	"RegisterDeviceToken":         true,
	"RequestRefund":               true,
	"GetPayout":                   true,
	"ListPayouts":                 true,
	"GetTicketPdf":                true,
	"HoldPayout":                  true,
	"ReleasePayout":               true,
	"FinalizeEventLayout":         true,
	"GeocodeSearch":               true,
	"GeocodeReverse":              true,
	"PresignedUpload":             true,
	"ProxiedUpload":               true,
}

// organizerOnlyOperations additionally require Role == ORGANIZER — the
// Organizer module's entire surface (08-api-requirements.md §9.2).
var organizerOnlyOperations = map[string]bool{
	"CreateEvent":         true,
	"ListEvents":          true,
	"GetEvent":            true,
	"UpdateEvent":         true,
	"SetEventLayout":      true,
	"SetFeeBearer":        true,
	"AddTicketType":       true,
	"UpdateTicketType":    true,
	"PublishEvent":        true,
	"CancelEvent":         true,
	"GetEventReport":      true,
	"GetPayout":           true,
	"ListPayouts":         true,
	"FinalizeEventLayout": true,
	"GeocodeSearch":       true,
	"GeocodeReverse":      true,
}

// adminOperations additionally require Role == ADMIN — Admin/Finance
// platform-wide reporting (FR-RPT-004).
var adminOperations = map[string]bool{
	"GetPlatformStats":            true,
	"ApproveOrganizerApplication": true,
	"RejectOrganizerApplication":  true,
	"UnlockAccount":               true,
	"HoldPayout":                  true,
	"ReleasePayout":               true,
}

// staffOperations additionally require Role == ORGANIZER or STAFF — the
// check-in scanning surface (14-attendance-module.md §4). STAFF-role
// account creation (FR-ORG-013, event-scoped invites) isn't built yet, so
// ORGANIZER covers this operation in practice for now.
var staffOperations = map[string]bool{
	"ValidateTicket": true,
}

// JWTAuthForOperations enforces Bearer JWT auth only for the operations
// whose OpenAPI security requirement is bearerAuth — RegisterHandlers has
// no per-route hook, so this is applied as a StrictMiddlewareFunc keyed by
// operationID instead (09-grpc-design.md §7's x-user-id, mirrored here at
// the REST boundary).
func JWTAuthForOperations(publicKey *rsa.PublicKey) generated.StrictMiddlewareFunc {
	return func(f generated.StrictHandlerFunc, operationID string) generated.StrictHandlerFunc {
		if !bearerProtectedOperations[operationID] {
			return f
		}
		return func(ctx echo.Context, request any) (any, error) {
			claims, err := httpmiddleware.ParseBearerToken(ctx.Request(), publicKey)
			if err != nil {
				var body generated.ErrorResponse
				body.Success = false
				body.Error.Code = "INVALID_TOKEN"
				body.Error.Message = "Missing or invalid access token."
				return nil, echo.NewHTTPError(http.StatusUnauthorized, body)
			}
			if organizerOnlyOperations[operationID] && claims.Role != "ORGANIZER" {
				var body generated.ErrorResponse
				body.Success = false
				body.Error.Code = "FORBIDDEN"
				body.Error.Message = "Organizer role required."
				return nil, echo.NewHTTPError(http.StatusForbidden, body)
			}
			if staffOperations[operationID] && claims.Role != "ORGANIZER" && claims.Role != "STAFF" {
				var body generated.ErrorResponse
				body.Success = false
				body.Error.Code = "FORBIDDEN"
				body.Error.Message = "Organizer or staff role required."
				return nil, echo.NewHTTPError(http.StatusForbidden, body)
			}
			if adminOperations[operationID] && claims.Role != "ADMIN" {
				var body generated.ErrorResponse
				body.Success = false
				body.Error.Code = "FORBIDDEN"
				body.Error.Message = "Admin role required."
				return nil, echo.NewHTTPError(http.StatusForbidden, body)
			}
			reqCtx := context.WithValue(ctx.Request().Context(), reqctx.UserIDKey, claims.Subject)
			reqCtx = context.WithValue(reqCtx, reqctx.RoleKey, claims.Role)
			reqCtx = context.WithValue(reqCtx, reqctx.OrgIDKey, claims.OrgID)
			reqCtx = context.WithValue(reqCtx, reqctx.TokenKey, strings.TrimPrefix(ctx.Request().Header.Get(echo.HeaderAuthorization), "Bearer "))
			ctx.SetRequest(ctx.Request().WithContext(reqCtx))
			return f(ctx, request)
		}
	}
}
