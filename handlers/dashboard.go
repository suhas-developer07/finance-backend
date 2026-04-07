package handlers

import (
	"finance-backend/services"
	"finance-backend/utils"
	"strconv"

	"github.com/labstack/echo/v4"
)

type DashboardHandler struct {
	service *services.DashboardService
}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{service: &services.DashboardService{}}
}

func (h *DashboardHandler) GetSummary(c echo.Context) error {
	summary, err := h.service.GetSummary()
	if err != nil {
		return utils.InternalError(c, "failed to compute summary")
	}

	return utils.Success(c, "summary retrieved successfully", summary)
}

func (h *DashboardHandler) GetCategoryTotals(c echo.Context) error {
	txType := c.QueryParam("type") // optional: "income" | "expense"

	totals, err := h.service.GetCategoryTotals(txType)
	if err != nil {
		return utils.InternalError(c, "failed to compute category totals")
	}

	return utils.Success(c, "category totals retrieved successfully", totals)
}

func (h *DashboardHandler) GetMonthlyTrends(c echo.Context) error {
	months, _ := strconv.Atoi(c.QueryParam("months"))
	if months < 1 {
		months = 6
	}

	trends, err := h.service.GetMonthlyTrends(months)
	if err != nil {
		return utils.InternalError(c, "failed to compute monthly trends")
	}

	return utils.Success(c, "monthly trends retrieved successfully", trends)
}

func (h *DashboardHandler) GetRecentActivity(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 {
		limit = 10
	}

	activity, err := h.service.GetRecentActivity(limit)
	if err != nil {
		return utils.InternalError(c, "failed to retrieve recent activity")
	}

	return utils.Success(c, "recent activity retrieved successfully", activity)
}
