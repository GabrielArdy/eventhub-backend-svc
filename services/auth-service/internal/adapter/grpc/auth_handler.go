// Package grpc is the inbound adapter — thin. Deserializes the request,
// calls exactly one use case, serializes the response. No business logic
// (07-backend-architecture.md §2.4).
package grpc

import (
	"context"
	"time"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	authv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/auth/v1"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/usecase"
)

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer

	register           *usecase.RegisterUseCase
	verifyEmail        *usecase.VerifyEmailUseCase
	login              *usecase.LoginUseCase
	refreshToken       *usecase.RefreshTokenUseCase
	forgotPassword     *usecase.ForgotPasswordUseCase
	resetPassword      *usecase.ResetPasswordUseCase
	applyOrganizer     *usecase.ApplyOrganizerUseCase
	approveOrganizer   *usecase.ApproveOrganizerApplicationUseCase
	rejectOrganizer    *usecase.RejectOrganizerApplicationUseCase
	getMe              *usecase.GetMeUseCase
	updateMe           *usecase.UpdateMeUseCase
	unlockAccount      *usecase.UnlockAccountUseCase
	getUserBirthInfo   *usecase.GetUserBirthInfoUseCase
}

func NewAuthHandler(
	register *usecase.RegisterUseCase,
	verifyEmail *usecase.VerifyEmailUseCase,
	login *usecase.LoginUseCase,
	refreshToken *usecase.RefreshTokenUseCase,
	forgotPassword *usecase.ForgotPasswordUseCase,
	resetPassword *usecase.ResetPasswordUseCase,
	applyOrganizer *usecase.ApplyOrganizerUseCase,
	approveOrganizer *usecase.ApproveOrganizerApplicationUseCase,
	rejectOrganizer *usecase.RejectOrganizerApplicationUseCase,
	getMe *usecase.GetMeUseCase,
	updateMe *usecase.UpdateMeUseCase,
	unlockAccount *usecase.UnlockAccountUseCase,
	getUserBirthInfo *usecase.GetUserBirthInfoUseCase,
) *AuthHandler {
	return &AuthHandler{
		register:         register,
		verifyEmail:      verifyEmail,
		login:            login,
		refreshToken:     refreshToken,
		forgotPassword:   forgotPassword,
		resetPassword:    resetPassword,
		applyOrganizer:   applyOrganizer,
		approveOrganizer: approveOrganizer,
		rejectOrganizer:  rejectOrganizer,
		getMe:            getMe,
		updateMe:         updateMe,
		unlockAccount:    unlockAccount,
		getUserBirthInfo: getUserBirthInfo,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	var dob *time.Time
	if req.GetDateOfBirth() != nil {
		t := req.GetDateOfBirth().AsTime()
		dob = &t
	}
	out, err := h.register.Execute(ctx, usecase.RegisterInput{
		FirstName:   req.GetFirstName(),
		MiddleName:  req.GetMiddleName(),
		LastName:    req.GetLastName(),
		DateOfBirth: dob,
		Email:       req.GetEmail(),
		Password:    req.GetPassword(),
		Role:        req.GetRole(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.RegisterResponse{UserId: out.UserID}, nil
}

func (h *AuthHandler) VerifyEmail(ctx context.Context, req *authv1.VerifyEmailRequest) (*authv1.VerifyEmailResponse, error) {
	if err := h.verifyEmail.Execute(ctx, req.GetToken()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.VerifyEmailResponse{Verified: true}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	out, err := h.login.Execute(ctx, usecase.LoginInput{Email: req.GetEmail(), Password: req.GetPassword()})
	if err != nil {
		// FR-AUTH-003's acceptance criteria requires the lockout expiry on
		// the response (X-Lockout-Until). It travels as a gRPC trailer,
		// not the status message, so it survives the generic
		// apperrors.ToGRPCStatus mapping unchanged.
		var lockedErr *apperrors.AccountLockedError
		if apperrors.As(err, &lockedErr) {
			_ = googlegrpc.SetTrailer(ctx, metadata.Pairs("x-lockout-until", lockedErr.LockedUntil.Format(time.RFC3339)))
		}
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.LoginResponse{
		AccessToken:       out.AccessToken,
		RefreshToken:      out.RefreshToken,
		ExpiresInSeconds:  int64(out.ExpiresIn.Seconds()),
		UserId:            out.UserID,
		Role:              out.Role,
	}, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	out, err := h.refreshToken.Execute(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.RefreshTokenResponse{
		AccessToken:      out.AccessToken,
		RefreshToken:     out.RefreshToken,
		ExpiresInSeconds: int64(out.ExpiresIn.Seconds()),
	}, nil
}

func (h *AuthHandler) ForgotPassword(ctx context.Context, req *authv1.ForgotPasswordRequest) (*authv1.ForgotPasswordResponse, error) {
	if err := h.forgotPassword.Execute(ctx, req.GetEmail()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.ForgotPasswordResponse{Sent: true}, nil
}

func (h *AuthHandler) ResetPassword(ctx context.Context, req *authv1.ResetPasswordRequest) (*authv1.ResetPasswordResponse, error) {
	if err := h.resetPassword.Execute(ctx, req.GetToken(), req.GetNewPassword()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.ResetPasswordResponse{Reset_: true}, nil
}

func (h *AuthHandler) ApplyOrganizer(ctx context.Context, req *authv1.ApplyOrganizerRequest) (*authv1.ApplyOrganizerResponse, error) {
	out, err := h.applyOrganizer.Execute(ctx, usecase.ApplyOrganizerInput{
		UserID:              req.GetUserId(),
		OrganizationName:    req.GetOrganizationName(),
		IdentityDocumentURL: req.GetIdentityDocumentUrl(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.ApplyOrganizerResponse{ApplicationId: out.ApplicationID, Status: out.Status}, nil
}

func (h *AuthHandler) ApproveOrganizerApplication(ctx context.Context, req *authv1.ApproveOrganizerApplicationRequest) (*authv1.ApproveOrganizerApplicationResponse, error) {
	out, err := h.approveOrganizer.Execute(ctx, req.GetApplicationId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.ApproveOrganizerApplicationResponse{UserId: out.UserID, OrgId: out.OrgID}, nil
}

func (h *AuthHandler) RejectOrganizerApplication(ctx context.Context, req *authv1.RejectOrganizerApplicationRequest) (*authv1.RejectOrganizerApplicationResponse, error) {
	if err := h.rejectOrganizer.Execute(ctx, req.GetApplicationId(), req.GetReason()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.RejectOrganizerApplicationResponse{Rejected: true}, nil
}

func (h *AuthHandler) GetMe(ctx context.Context, req *authv1.GetMeRequest) (*authv1.GetMeResponse, error) {
	out, err := h.getMe.Execute(ctx, req.GetUserId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return meToProto(out), nil
}

func (h *AuthHandler) UpdateMe(ctx context.Context, req *authv1.UpdateMeRequest) (*authv1.UpdateMeResponse, error) {
	var dob *time.Time
	if req.GetDateOfBirth() != nil {
		t := req.GetDateOfBirth().AsTime()
		dob = &t
	}
	out, err := h.updateMe.Execute(ctx, usecase.UpdateMeInput{
		UserID:      req.GetUserId(),
		FirstName:   req.GetFirstName(),
		MiddleName:  req.GetMiddleName(),
		LastName:    req.GetLastName(),
		DateOfBirth: dob,
		AvatarURL:   req.GetAvatarUrl(),
	})
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.UpdateMeResponse{UserId: out.UserID, FullName: out.FullName, AvatarUrl: out.AvatarURL}, nil
}

func (h *AuthHandler) GetUserBirthInfo(ctx context.Context, req *authv1.GetUserBirthInfoRequest) (*authv1.GetUserBirthInfoResponse, error) {
	out, err := h.getUserBirthInfo.Execute(ctx, req.GetUserId())
	if err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	resp := &authv1.GetUserBirthInfoResponse{HasDateOfBirth: out.HasDateOfBirth}
	if out.DateOfBirth != nil {
		resp.DateOfBirth = timestamppb.New(*out.DateOfBirth)
	}
	return resp, nil
}

func (h *AuthHandler) UnlockAccount(ctx context.Context, req *authv1.UnlockAccountRequest) (*authv1.UnlockAccountResponse, error) {
	if err := h.unlockAccount.Execute(ctx, req.GetUserId()); err != nil {
		return nil, apperrors.ToGRPCStatus(err)
	}
	return &authv1.UnlockAccountResponse{Unlocked: true}, nil
}

func meToProto(out *usecase.MeOutput) *authv1.GetMeResponse {
	resp := &authv1.GetMeResponse{
		UserId:        out.UserID,
		FullName:      out.FullName,
		Email:         out.Email,
		Role:          out.Role,
		AvatarUrl:     out.AvatarURL,
		EmailVerified: out.EmailVerified,
		FirstName:     out.FirstName,
		MiddleName:    out.MiddleName,
		LastName:      out.LastName,
		NameConfirmed: out.NameConfirmed,
	}
	if t, err := timestampFromRFC3339(out.CreatedAt); err == nil {
		resp.CreatedAt = timestamppb.New(t)
	}
	if out.DateOfBirth != nil {
		resp.DateOfBirth = timestamppb.New(*out.DateOfBirth)
	}
	return resp
}
