package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/mediaclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

type MediaHandler struct {
	media *mediaclient.Client
}

func NewMediaHandler(media *mediaclient.Client) *MediaHandler {
	return &MediaHandler{media: media}
}

func tokenFromCtx(ctx context.Context) string {
	token, _ := ctx.Value(reqctx.TokenKey).(string)
	return token
}

func (h *MediaHandler) PresignedUpload(ctx context.Context, request generated.PresignedUploadRequestObject) (generated.PresignedUploadResponseObject, error) {
	result, err := h.media.PresignedUpload(ctx, tokenFromCtx(ctx), string(request.Body.Purpose), request.Body.ContentType)
	if err != nil {
		return nil, mediaHTTPError(err)
	}
	out := generated.PresignedUpload200JSONResponse{Success: true}
	out.Data.AssetId = &result.AssetID
	out.Data.UploadUrl = &result.UploadURL
	out.Data.PublicUrl = &result.PublicURL
	return out, nil
}

// ProxiedUpload reads the incoming multipart body once (media-service's
// own proxied path buffers to its size cap synchronously either way — see
// mediaclient.ProxiedUpload's doc comment), extracts purpose + the file
// part, and forwards both to media-service.
func (h *MediaHandler) ProxiedUpload(ctx context.Context, request generated.ProxiedUploadRequestObject) (generated.ProxiedUploadResponseObject, error) {
	if request.Body == nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "missing multipart body"}))
	}

	var purpose string
	var fileBytes []byte
	var filename, contentType string

	for {
		part, err := request.Body.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid multipart body"}))
		}
		switch part.FormName() {
		case "purpose":
			b, _ := io.ReadAll(part)
			purpose = string(b)
		case "file":
			filename = part.FileName()
			contentType = part.Header.Get("Content-Type")
			fileBytes, err = io.ReadAll(part)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "could not read file part"}))
			}
		}
		part.Close()
	}

	if purpose == "" || len(fileBytes) == 0 {
		return nil, echo.NewHTTPError(http.StatusBadRequest, errorBody(apiError{HTTPStatus: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "purpose and file are required"}))
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	result, err := h.media.ProxiedUpload(ctx, tokenFromCtx(ctx), purpose, filename, contentType, fileBytes)
	if err != nil {
		return nil, mediaHTTPError(err)
	}
	out := generated.ProxiedUpload200JSONResponse{Success: true}
	out.Data.AssetId = &result.AssetID
	out.Data.Url = &result.URL
	out.Data.ThumbUrl = &result.ThumbURL
	return out, nil
}

func mediaHTTPError(err error) error {
	var mediaErr *mediaclient.Error
	if errors.As(err, &mediaErr) {
		return echo.NewHTTPError(mediaErr.HTTPStatus, errorBody(apiError{HTTPStatus: mediaErr.HTTPStatus, Code: mediaErr.Code, Message: mediaErr.Message}))
	}
	return echo.NewHTTPError(http.StatusServiceUnavailable, errorBody(apiError{HTTPStatus: http.StatusServiceUnavailable, Code: "SERVICE_UNAVAILABLE", Message: "media-service is temporarily unavailable"}))
}
