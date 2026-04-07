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

type TransactionHandler struct {
	service *services.TransactionService
}

func NewTransactionHandler() *TransactionHandler {
	return &TransactionHandler{service: &services.TransactionService{}}
}
func (h *TransactionHandler) Create(c echo.Context) error {
	var req models.CreateTransactionRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	createdBy := c.Get("user_id").(string)
	tx, err := h.service.Create(req, createdBy)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}

	return utils.Created(c, "transaction created successfully", tx)
}

func (h *TransactionHandler) GetAll(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filter := models.TransactionFilter{
		Type:      c.QueryParam("type"),
		Category:  c.QueryParam("category"),
		StartDate: c.QueryParam("start_date"),
		EndDate:   c.QueryParam("end_date"),
		Page:      page,
		Limit:     limit,
	}

	transactions, total, err := h.service.GetAll(filter)
	if err != nil {
		return utils.InternalError(c, "failed to retrieve transactions")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	return utils.Success(c, "transactions retrieved successfully", utils.PaginatedResponse{
		Items:      transactions,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int64(math.Ceil(float64(total) / float64(limit))),
	})
}

func (h *TransactionHandler) GetByID(c echo.Context) error {
	id := c.Param("id")

	tx, err := h.service.GetByID(id)
	if errors.Is(err, services.ErrTransactionNotFound) {
		return utils.NotFound(c, "transaction not found")
	}
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}

	return utils.Success(c, "transaction retrieved successfully", tx)
}

// Update godoc
// PUT /api/transactions/:id
// Updates an existing transaction. Admin only.
func (h *TransactionHandler) Update(c echo.Context) error {
	id := c.Param("id")

	var req models.UpdateTransactionRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	tx, err := h.service.Update(id, req)
	if errors.Is(err, services.ErrTransactionNotFound) {
		return utils.NotFound(c, "transaction not found")
	}
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}

	return utils.Success(c, "transaction updated successfully", tx)
}

func (h *TransactionHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	err := h.service.Delete(id)
	if errors.Is(err, services.ErrTransactionNotFound) {
		return utils.NotFound(c, "transaction not found")
	}
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}

	return utils.Success(c, "transaction deleted successfully", nil)
}
