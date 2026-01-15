package handlers

import (
	"net/http"

	calcServ "backend/internal/calculationService"
	errPkg "backend/internal/pgk/errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type CalculationHandler struct {
	service calcServ.CalculationService
}

func NewCalculationHandler(s calcServ.CalculationService) *CalculationHandler {
	return &CalculationHandler{service: s}
}

func (h *CalculationHandler) Get(c echo.Context) error {
	calculations, err := h.service.GetAll()

	if err != nil {
		return c.JSON(http.StatusInternalServerError, errPkg.NewAppError("Could not get calculations"))
	}
	return c.JSON(http.StatusOK, calculations)
}

func (h *CalculationHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Invalid ID"))
	}
	calculation, err := h.service.GetByID(id)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, errPkg.NewAppError("Could not get calculation"))
	}
	return c.JSON(http.StatusOK, calculation)
}

func (h *CalculationHandler) Post(c echo.Context) error {
	var req calcServ.CalculationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Invalid request"))
	}

	calc, err := h.service.Create(req.Expression)

	if err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Could not create calculation"))
	}

	return c.JSON(http.StatusCreated, calc)
}

func (h *CalculationHandler) Patch(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Invalid ID"))
	}

	var req calcServ.CalculationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Invalid request"))
	}

	calc, err := h.service.Update(id, req.Expression)
	if err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Could not update calculation"))
	}

	return c.JSON(http.StatusOK, calc)
}

func (h *CalculationHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Invalid ID"))
	}
	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusBadRequest, errPkg.NewAppError("Could not delete calculation"))
	}

	return c.NoContent(http.StatusNoContent)
}
