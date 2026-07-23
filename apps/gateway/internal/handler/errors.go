package handler

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// apiError is the Gateway-side, transport-agnostic shape of a mapped
// backend error, built from the gRPC status set by
// pkg/errors.ToGRPCStatus on the originating service.
type apiError struct {
	HTTPStatus int
	Code       string
	Message    string
}

// httpStatusByCode is keyed by the stable string code carried in the gRPC
// status *message* (not the gRPC code itself) — this is the source of
// truth (19-api-contracts.md §5 Error Catalog), since several distinct
// codes (ACCOUNT_LOCKED, SEAT_LOCKED, ORGANIZER_APPLICATION_PENDING) all
// share codes.FailedPrecondition but map to different HTTP statuses.
var httpStatusByCode = map[string]int{
	"VALIDATION_ERROR":              http.StatusBadRequest,
	"INVALID_CREDENTIALS":           http.StatusUnauthorized,
	"INVALID_TOKEN":                 http.StatusUnauthorized,
	"ACCOUNT_NOT_VERIFIED":          http.StatusForbidden,
	"FORBIDDEN":                     http.StatusForbidden,
	"ORGANIZER_NOT_VERIFIED":        http.StatusForbidden,
	"ACCOUNT_LOCKED":                http.StatusLocked,
	"NOT_FOUND":                     http.StatusNotFound,
	"SEAT_LOCKED":                   http.StatusConflict,
	"QUOTA_EXCEEDED":                http.StatusConflict,
	"ORDER_NOT_PENDING":             http.StatusConflict,
	"EMAIL_ALREADY_EXISTS":          http.StatusConflict,
	"ORGANIZER_APPLICATION_PENDING": http.StatusConflict,
	"TICKET_TYPE_LIMIT_EXCEEDED":    http.StatusConflict,
	"EVENT_NOT_DRAFT":               http.StatusConflict,
	"EDIT_LOCKED":                   http.StatusConflict,
	"EVENT_NOT_PUBLISHED":           http.StatusConflict,
	"INCOMPLETE_EVENT":              http.StatusConflict,
	"CAPACITY_EXCEEDED":             http.StatusConflict,
	"TICKET_TYPE_NOT_FOUND":         http.StatusNotFound,
	"EVENT_NOT_ON_SALE":             http.StatusConflict,
	"TICKET_TYPE_OFF_SALE":          http.StatusConflict,
	"USER_QUOTA_EXCEEDED":           http.StatusConflict,
	"NOT_REFUNDABLE":                http.StatusConflict,
	"TICKET_ALREADY_USED":           http.StatusConflict,
	"EVENT_ONGOING":                 http.StatusUnprocessableEntity,
	"SERVICE_UNAVAILABLE":           http.StatusServiceUnavailable,
	"GATEWAY_TIMEOUT":               http.StatusServiceUnavailable,
}

var friendlyMessages = map[string]string{
	"INVALID_CREDENTIALS":           "Invalid email or password.",
	"ACCOUNT_LOCKED":                "This account is temporarily locked due to too many failed login attempts.",
	"ACCOUNT_NOT_VERIFIED":          "Please verify your email before logging in.",
	"EMAIL_ALREADY_EXISTS":          "This email is already registered.",
	"INVALID_TOKEN":                 "This link is invalid or has expired.",
	"ORGANIZER_APPLICATION_PENDING": "You already have a pending organizer application.",
}

// mapGRPCError implements 13-error-handling.md §2's Gateway mapping.
func mapGRPCError(err error) apiError {
	st, ok := status.FromError(err)
	if !ok {
		return apiError{HTTPStatus: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "Something went wrong."}
	}

	code := st.Message()
	if httpStatus, known := httpStatusByCode[code]; known {
		msg, hasFriendly := friendlyMessages[code]
		if !hasFriendly {
			msg = code
		}
		return apiError{HTTPStatus: httpStatus, Code: code, Message: msg}
	}

	switch st.Code() {
	case codes.InvalidArgument:
		return apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: st.Message()}
	case codes.Unauthenticated:
		return apiError{HTTPStatus: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: st.Message()}
	case codes.PermissionDenied:
		return apiError{HTTPStatus: http.StatusForbidden, Code: "FORBIDDEN", Message: st.Message()}
	case codes.NotFound:
		return apiError{HTTPStatus: http.StatusNotFound, Code: "NOT_FOUND", Message: st.Message()}
	case codes.FailedPrecondition, codes.AlreadyExists:
		return apiError{HTTPStatus: http.StatusConflict, Code: code, Message: st.Message()}
	case codes.Unavailable, codes.DeadlineExceeded:
		return apiError{HTTPStatus: http.StatusServiceUnavailable, Code: "SERVICE_UNAVAILABLE", Message: "The service is temporarily unavailable."}
	default:
		return apiError{HTTPStatus: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "Something went wrong."}
	}
}
