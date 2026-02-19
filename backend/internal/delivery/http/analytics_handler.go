package handler

import (
	"net/http"
	"sociomile-backend/internal/usecase"

	"github.com/labstack/echo/v4"
)

type AnalyticsHandler struct {
	useCase usecase.AnalyticsUseCase
}

func NewAnalyticsHandler(g *echo.Group, useCase usecase.AnalyticsUseCase) {
	handler := &AnalyticsHandler{
		useCase: useCase,
	}
	g.GET("/analytics/dashboard", handler.GetDashboard)
}

// GetDashboard godoc
// @Summary      Get Analytics Dashboard
// @Description  Get metrics for Answer Rate Time (ART) and Agent Productivity
// @Tags         analytics
// @Accept       json
// @Produce      json
// @Param        tenant_id query string false "Tenant ID"
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      500 {object} map[string]string
// @Router       /analytics/dashboard [get]
func (h *AnalyticsHandler) GetDashboard(c echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		tenantID = c.QueryParam("tenant_id")
	}

	data, err := h.useCase.GetDashboardData(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, data)
}
