package handlers

import (
	"errors"
	"finance-backend/models"
	"finance-backend/services"
	"finance-backend/utils"
	"math"
	"strconv"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{service: &services.UserService{}}
}

func (h *UserHandler) GetAll(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	users, total, err := h.service.GetAll(page, limit)
	if err != nil {
		return utils.InternalError(c, "failed to retrieve users")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	return utils.Success(c, "users retrieved successfully", utils.PaginatedResponse{
		Items:      users,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int64(math.Ceil(float64(total) / float64(limit))),
	})
}

func (h *UserHandler) UpdateRole(c echo.Context) error {
	targetID := c.Param("id")
	requesterID := c.Get("user_id").(string)

	var req models.UpdateRoleRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	user, err := h.service.UpdateRole(targetID, requesterID, req)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			return utils.NotFound(c, "user not found")
		}
		return utils.BadRequest(c, err.Error())
	}

	return utils.Success(c, "user role updated successfully", user)
}

func (h *UserHandler) UpdateStatus(c echo.Context) error {
	targetID := c.Param("id")
	requesterID := c.Get("user_id").(string)

	var req models.UpdateStatusRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	user, err := h.service.UpdateStatus(targetID, requesterID, req)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			return utils.NotFound(c, "user not found")
		}
		return utils.BadRequest(c, err.Error())
	}

	return utils.Success(c, "user status updated successfully", user)
}
