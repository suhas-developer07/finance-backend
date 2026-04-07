package handlers

import (
	"errors"
	"finance-backend/models"
	"finance-backend/services"
	"finance-backend/utils"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{service: &services.AuthService{}}
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req models.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	user, err := h.service.Register(req)
	if errors.Is(err, services.ErrEmailTaken) {
		return utils.Conflict(c, "an account with this email already exists")
	}
	if err != nil {
		return utils.InternalError(c, "failed to create account")
	}

	return utils.Created(c, "account created successfully", user)
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	token, user, err := h.service.Login(req)
	if errors.Is(err, services.ErrInvalidCreds) {
		return utils.Unauthorized(c, "invalid email or password")
	}
	if errors.Is(err, services.ErrAccountInactive) {
		return utils.Forbidden(c, "your account has been deactivated, please contact an administrator")
	}
	if err != nil {
		return utils.InternalError(c, "login failed")
	}

	return utils.Success(c, "login successful", echo.Map{
		"token": token,
		"user":  user,
	})
}
