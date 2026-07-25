// Package http is media-service's entire public surface — this is the
// first backend service with no gRPC at all (03-file-upload-service.md's
// own reasoning: multipart bodies don't fit gRPC well). Uses Echo, the
// same framework the Gateway already depends on.
package http

import (
	"crypto/rsa"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/pkg/httpmiddleware"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/usecase"
)

// maxProxiedBodyBytes caps the in-memory read for the proxied path
// (event_poster) — matches domain's 8MB event_poster limit plus headroom;
// http.MaxBytesReader rejects anything larger before it fully buffers.
const maxProxiedBodyBytes = 10 << 20

type Handler struct {
	presignedUpload *usecase.PresignedUploadUseCase
	proxiedUpload   *usecase.ProxiedUploadUseCase
	publicKey       *rsa.PublicKey
}

func NewHandler(presignedUpload *usecase.PresignedUploadUseCase, proxiedUpload *usecase.ProxiedUploadUseCase, publicKey *rsa.PublicKey) *Handler {
	return &Handler{presignedUpload: presignedUpload, proxiedUpload: proxiedUpload, publicKey: publicKey}
}

func (h *Handler) Register(e *echo.Echo) {
	e.GET("/health", h.health)
	group := e.Group("", httpmiddleware.JWTAuth(h.publicKey))
	group.POST("/presigned-upload", h.presignedUploadHandler)
	group.POST("/upload", h.proxiedUploadHandler)
}

func (h *Handler) health(c echo.Context) error {
	return c.JSON(http.StatusOK, envelope(true, map[string]string{"status": "ok"}))
}

type presignedUploadRequest struct {
	Purpose     string `json:"purpose"`
	ContentType string `json:"content_type"`
}

func (h *Handler) presignedUploadHandler(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	var req presignedUploadRequest
	if err := c.Bind(&req); err != nil {
		return errResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
	}

	out, err := h.presignedUpload.Execute(c.Request().Context(), usecase.PresignedUploadInput{
		UploaderUserID: userID,
		Purpose:        req.Purpose,
		ContentType:    req.ContentType,
	})
	if err != nil {
		return mapUsecaseError(c, err)
	}

	return c.JSON(http.StatusOK, envelope(true, map[string]string{
		"asset_id":   out.AssetID,
		"upload_url": out.UploadURL,
		"public_url": out.PublicURL,
	}))
}

func (h *Handler) proxiedUploadHandler(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	purpose := c.FormValue("purpose")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return errResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "missing file field")
	}
	src, err := fileHeader.Open()
	if err != nil {
		return errResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "could not read uploaded file")
	}
	defer src.Close()

	body, err := io.ReadAll(http.MaxBytesReader(c.Response(), src, maxProxiedBodyBytes))
	if err != nil {
		return errResponse(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "file exceeds the size limit for this purpose")
	}

	declaredContentType := fileHeader.Header.Get("Content-Type")
	out, err := h.proxiedUpload.Execute(c.Request().Context(), usecase.ProxiedUploadInput{
		UploaderUserID:      userID,
		Purpose:             purpose,
		DeclaredContentType: declaredContentType,
		Body:                body,
	})
	if err != nil {
		return mapUsecaseError(c, err)
	}

	return c.JSON(http.StatusOK, envelope(true, map[string]string{
		"asset_id":  out.AssetID,
		"url":       out.URL,
		"thumb_url": out.ThumbURL,
	}))
}

func envelope(success bool, data any) map[string]any {
	return map[string]any{"success": success, "data": data}
}

func errResponse(c echo.Context, status int, code, message string) error {
	return c.JSON(status, map[string]any{
		"success": false,
		"error":   map[string]string{"code": code, "message": message},
	})
}
