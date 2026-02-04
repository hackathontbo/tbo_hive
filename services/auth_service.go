package services

import (
	"context"
	"errors"
	"tbo_backend/dtos"
	"tbo_backend/repositories"
	"tbo_backend/utils"
)

// AuthService defines the interface for authentication logic
type AuthService interface {
	Login(ctx context.Context, req *dtos.LoginRequest) (*dtos.LoginResponse, error)
	ValidateOtp(ctx context.Context, req *dtos.VerifyOtpRequest) (*dtos.VerifyOtpResponse, error)
}

// AuthServiceImpl implements AuthService
type AuthServiceImpl struct {
	userRepo repositories.UserRepository
}

func NewAuthServiceImpl(userRepo repositories.UserRepository) AuthService {
	return &AuthServiceImpl{
		userRepo: userRepo,
	}
}

func (s *AuthServiceImpl) Login(ctx context.Context, req *dtos.LoginRequest) (*dtos.LoginResponse, error) {
	// 1. Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return nil, err
	}

	// 2. Upsert OTP to database
	if err := s.userRepo.UpsertLoginOtp(ctx, req.Mobile, otp); err != nil {
		return nil, err
	}

	// 3. Send OTP to mobile number
	if !utils.PushMobileOtp(req.Mobile, otp) {
		return nil, errors.New("failed to push mobile otp")
	}

	return &dtos.LoginResponse{
		Status: true,
		Msg:    "OTP sent successfully",
	}, nil
}

func (s *AuthServiceImpl) ValidateOtp(ctx context.Context, req *dtos.VerifyOtpRequest) (*dtos.VerifyOtpResponse, error) {
	name, err := s.userRepo.ValidateOtp(ctx, req.Mobile, req.Otp)
	if err != nil {
		return nil, err
	}
	if name == "" {
		// Name empty means not found/invalid in our repository logic
		return &dtos.VerifyOtpResponse{
			Status: false,
			Msg:    "Invalid OTP",
		}, nil
	}

	// Generate Token in Service layer logic, or keep it in handler?
	// The original logic had token generation in Handler.
	// Ideally, Service should return the token if it's "logging in".
	// Or return user info and let handler generate token.
	// But "ValidateOtp" implies completing login.
	// The DTO has "Token" field. So let's generate it here or return enough info to generate it.
	// Actually, utils.GenerateJWTToken needs mobile and name. We have both.

	token := utils.GenerateJWTToken(&req.Mobile, &name)
	if token == "" {
		return nil, errors.New("failed to generate token")
	}

	return &dtos.VerifyOtpResponse{
		Status: true,
		Token:  token,
	}, nil
}
