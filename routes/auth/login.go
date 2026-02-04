package auth

import (
	"tbo_backend/dtos"
	"tbo_backend/objects"
	"tbo_backend/services"
	"tbo_backend/utils"
	"tbo_backend/validations"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	// handling exception
	defer utils.HandleHttpPanic(c)

	// declare the request dto
	req := new(dtos.LoginRequest)

	// Parse the JSON request body
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// validate the request
	validate := validations.ValidateLoginRequest(req)
	if !validate.Status {
		return c.Status(fiber.StatusOK).JSON(validate)
	}

	// Use Service
	resp, err := h.authService.Login(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// return response
	return c.Status(fiber.StatusOK).JSON(resp)
}

func (h *AuthHandler) ValidateOtp(c *fiber.Ctx) error {
	// handling exception
	defer utils.HandleHttpPanic(c)

	// declare the request dto
	req := new(dtos.VerifyOtpRequest)

	// Parse the JSON request body
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// validate the request
	valid := validations.ValidateVerifyOtpRequest(req)
	if !valid.Status {
		return c.Status(fiber.StatusOK).JSON(valid)
	}

	// Use Service
	resp, err := h.authService.ValidateOtp(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// return response
	return c.Status(fiber.StatusOK).JSON(resp)
}
