package http

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/domain"
)

// mapUsecaseError translates domain validation sentinels to this
// service's REST envelope — media-service has no shared pkg/errors
// dependency on gRPC status codes since it speaks HTTP only.
func mapUsecaseError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrUnknownPurpose):
		return errResponse(c, http.StatusBadRequest, "UNKNOWN_PURPOSE", "unknown upload purpose")
	case errors.Is(err, domain.ErrContentTypeNotAllowed):
		return errResponse(c, http.StatusBadRequest, "CONTENT_TYPE_NOT_ALLOWED", "content type not allowed for this purpose")
	case errors.Is(err, domain.ErrFileTooLarge):
		return errResponse(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "file exceeds this purpose's size limit")
	case errors.Is(err, domain.ErrWrongUploadMode):
		return errResponse(c, http.StatusBadRequest, "WRONG_UPLOAD_MODE", "this purpose does not use the requested upload endpoint")
	default:
		return errResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
	}
}
