// Package handler implements one file per REST resource, thin
// (06-monorepo-structure.md §3.1) — deserialize (already done by the
// generated strict-server layer), call exactly one gRPC client method,
// map the response/error, done.
package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/reqctx"
)

const refreshTokenCookieName = "refresh_token"

type AuthHandler struct {
	auth *grpcclient.AuthServiceClient
}

func NewAuthHandler(auth *grpcclient.AuthServiceClient) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) RegisterUser(ctx context.Context, request generated.RegisterUserRequestObject) (generated.RegisterUserResponseObject, error) {
	req := &authv1.RegisterRequest{
		FirstName: request.Body.FirstName,
		LastName:  request.Body.LastName,
		Email:     string(request.Body.Email),
		Password:  request.Body.Password,
		Role:      string(request.Body.Role),
	}
	if request.Body.MiddleName != nil {
		req.MiddleName = *request.Body.MiddleName
	}
	if request.Body.DateOfBirth != nil {
		req.DateOfBirth = timestamppb.New(request.Body.DateOfBirth.Time)
	}
	resp, err := h.auth.Register(ctx, req)
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return generated.RegisterUser400JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.RegisterUser409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.RegisterUser201JSONResponse{}
	out.Data.UserId = &resp.UserId
	return out, nil
}

func (h *AuthHandler) VerifyEmail(ctx context.Context, request generated.VerifyEmailRequestObject) (generated.VerifyEmailResponseObject, error) {
	resp, err := h.auth.VerifyEmail(ctx, &authv1.VerifyEmailRequest{Token: request.Body.Token})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.VerifyEmail401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.VerifyEmail200JSONResponse{}
	out.Data.Verified = &resp.Verified
	return out, nil
}

func (h *AuthHandler) Login(ctx context.Context, request generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	var trailer metadata.MD
	resp, err := h.auth.Login(ctx, &authv1.LoginRequest{
		Email:    string(request.Body.Email),
		Password: request.Body.Password,
	}, grpc.Trailer(&trailer))
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusUnauthorized:
			return generated.Login401JSONResponse(errorBody(apiErr)), nil
		case http.StatusLocked:
			out := generated.Login423JSONResponse{Body: errorBody(apiErr)}
			if vals := trailer.Get("x-lockout-until"); len(vals) > 0 {
				if t, parseErr := time.Parse(time.RFC3339, vals[0]); parseErr == nil {
					out.Headers.XLockoutUntil = &t
				}
			}
			return out, nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}

	out := generated.Login200JSONResponse{}
	out.Body.Data.AccessToken = &resp.AccessToken
	expiresIn := int(resp.ExpiresInSeconds)
	out.Body.Data.ExpiresInSeconds = &expiresIn
	out.Body.Data.UserId = &resp.UserId
	out.Body.Data.Role = &resp.Role
	cookie := refreshTokenCookie(resp.RefreshToken, 7*24*time.Hour)
	setCookie := cookie.String()
	out.Headers.SetCookie = &setCookie
	return out, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, request generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	resp, err := h.auth.RefreshToken(ctx, &authv1.RefreshTokenRequest{RefreshToken: request.Params.RefreshToken})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.RefreshToken401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}

	out := generated.RefreshToken200JSONResponse{}
	out.Body.Data.AccessToken = &resp.AccessToken
	expiresIn := int(resp.ExpiresInSeconds)
	out.Body.Data.ExpiresInSeconds = &expiresIn
	cookie := refreshTokenCookie(resp.RefreshToken, 7*24*time.Hour)
	setCookie := cookie.String()
	out.Headers.SetCookie = &setCookie
	return out, nil
}

func (h *AuthHandler) ForgotPassword(ctx context.Context, request generated.ForgotPasswordRequestObject) (generated.ForgotPasswordResponseObject, error) {
	resp, err := h.auth.ForgotPassword(ctx, &authv1.ForgotPasswordRequest{Email: string(request.Body.Email)})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ForgotPassword200JSONResponse{}
	out.Data.Sent = &resp.Sent
	return out, nil
}

func (h *AuthHandler) ResetPassword(ctx context.Context, request generated.ResetPasswordRequestObject) (generated.ResetPasswordResponseObject, error) {
	resp, err := h.auth.ResetPassword(ctx, &authv1.ResetPasswordRequest{
		Token:       request.Body.Token,
		NewPassword: request.Body.NewPassword,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.ResetPassword401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ResetPassword200JSONResponse{}
	out.Data.Reset = &resp.Reset_
	return out, nil
}

// ApplyOrganizer requires an authenticated END_USER — the caller's user_id
// is populated into ctx by pkg/httpmiddleware.JWTAuth upstream and read
// here via echo.Context (bridged in main.go's route registration).
func (h *AuthHandler) ApplyOrganizer(ctx context.Context, request generated.ApplyOrganizerRequestObject) (generated.ApplyOrganizerResponseObject, error) {
	userID, _ := ctx.Value(reqctx.UserIDKey).(string)
	resp, err := h.auth.ApplyOrganizer(ctx, &authv1.ApplyOrganizerRequest{
		UserId:              userID,
		OrganizationName:    request.Body.OrganizationName,
		IdentityDocumentUrl: request.Body.IdentityDocumentUrl,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		switch apiErr.HTTPStatus {
		case http.StatusUnauthorized:
			return generated.ApplyOrganizer401JSONResponse(errorBody(apiErr)), nil
		case http.StatusConflict:
			return generated.ApplyOrganizer409JSONResponse(errorBody(apiErr)), nil
		default:
			return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
		}
	}
	out := generated.ApplyOrganizer201JSONResponse{}
	out.Data.ApplicationId = &resp.ApplicationId
	status := generated.ApplyOrganizerResponseDataStatus(resp.Status)
	out.Data.Status = &status
	return out, nil
}

func (h *AuthHandler) GetMe(ctx context.Context, request generated.GetMeRequestObject) (generated.GetMeResponseObject, error) {
	userID, _ := ctx.Value(reqctx.UserIDKey).(string)
	resp, err := h.auth.GetMe(ctx, &authv1.GetMeRequest{UserId: userID})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.GetMe401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	return generated.GetMe200JSONResponse(meBody(resp)), nil
}

func (h *AuthHandler) UpdateMe(ctx context.Context, request generated.UpdateMeRequestObject) (generated.UpdateMeResponseObject, error) {
	userID, _ := ctx.Value(reqctx.UserIDKey).(string)
	req := &authv1.UpdateMeRequest{UserId: userID}
	if request.Body.FirstName != nil {
		req.FirstName = *request.Body.FirstName
	}
	if request.Body.MiddleName != nil {
		req.MiddleName = *request.Body.MiddleName
	}
	if request.Body.LastName != nil {
		req.LastName = *request.Body.LastName
	}
	if request.Body.DateOfBirth != nil {
		req.DateOfBirth = timestamppb.New(request.Body.DateOfBirth.Time)
	}
	if request.Body.AvatarUrl != nil {
		req.AvatarUrl = *request.Body.AvatarUrl
	}
	if _, err := h.auth.UpdateMe(ctx, req); err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusUnauthorized {
			return generated.UpdateMe401JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	// UpdateMe's gRPC response only echoes the updated fields; fetch the
	// full profile so the REST response matches GetMe's shape exactly.
	me, err := h.auth.GetMe(ctx, &authv1.GetMeRequest{UserId: userID})
	if err != nil {
		apiErr := mapGRPCError(err)
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	return generated.UpdateMe200JSONResponse(meBody(me)), nil
}

// ApproveOrganizerApplication, RejectOrganizerApplication, and
// UnlockAccount (below) implement FR-ADM-001/002 by exposing RPCs that
// have existed on auth-service since it was first built — this is new
// Gateway routing only, no new service, per the Conformist pattern
// (05-domain-driven-design.md §6): Admin has no independent model of its
// own here, it just calls auth-service's existing operations.
func (h *AuthHandler) ApproveOrganizerApplication(ctx context.Context, request generated.ApproveOrganizerApplicationRequestObject) (generated.ApproveOrganizerApplicationResponseObject, error) {
	resp, err := h.auth.ApproveOrganizerApplication(ctx, &authv1.ApproveOrganizerApplicationRequest{ApplicationId: request.Id})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusNotFound {
			return generated.ApproveOrganizerApplication404JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.ApproveOrganizerApplication200JSONResponse{Success: true}
	out.Data.UserId = &resp.UserId
	out.Data.OrgId = &resp.OrgId
	return out, nil
}

func (h *AuthHandler) RejectOrganizerApplication(ctx context.Context, request generated.RejectOrganizerApplicationRequestObject) (generated.RejectOrganizerApplicationResponseObject, error) {
	resp, err := h.auth.RejectOrganizerApplication(ctx, &authv1.RejectOrganizerApplicationRequest{
		ApplicationId: request.Id,
		Reason:        request.Body.Reason,
	})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusNotFound {
			return generated.RejectOrganizerApplication404JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.RejectOrganizerApplication200JSONResponse{Success: true}
	out.Data.Rejected = &resp.Rejected
	return out, nil
}

func (h *AuthHandler) UnlockAccount(ctx context.Context, request generated.UnlockAccountRequestObject) (generated.UnlockAccountResponseObject, error) {
	resp, err := h.auth.UnlockAccount(ctx, &authv1.UnlockAccountRequest{UserId: request.Id})
	if err != nil {
		apiErr := mapGRPCError(err)
		if apiErr.HTTPStatus == http.StatusNotFound {
			return generated.UnlockAccount404JSONResponse(errorBody(apiErr)), nil
		}
		return nil, echo.NewHTTPError(apiErr.HTTPStatus, errorBody(apiErr))
	}
	out := generated.UnlockAccount200JSONResponse{Success: true}
	out.Data.Unlocked = &resp.Unlocked
	return out, nil
}
