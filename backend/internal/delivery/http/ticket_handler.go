package handler

import (
	"fmt"
	"net/http"
	"sociomile-backend/internal/usecase"
	"strings"

	"github.com/labstack/echo/v4"
)

type TicketHandler struct {
	useCase usecase.TicketUseCase
}

func NewTicketHandler(g *echo.Group, useCase usecase.TicketUseCase) {
	handler := &TicketHandler{
		useCase: useCase,
	}
	g.POST("/tickets", handler.Create)
	g.GET("/tickets", handler.GetTickets)
	g.GET("/tickets/:id", handler.GetTicket)
	g.PATCH("/tickets/:id", handler.Update)
}

type CreateTicketRequest struct {
	ConversationID string `json:"conversation_id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Priority       string `json:"priority"`
}

// Create godoc
// @Summary      Create Ticket
// @Description  Escalate a conversation to a ticket
// @Tags         tickets
// @Accept       json
// @Produce      json
// @Param        request body CreateTicketRequest true "Ticket Details"
// @Security     BearerAuth
// @Success      201 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      403 {object} map[string]string
// @Failure      409 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /tickets [post]
func (h *TicketHandler) Create(c echo.Context) error {
	var req CreateTicketRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		tenantID = c.QueryParam("tenant_id")
	}

	roleRaw := c.Get("role")
	role := ""
	if roleRaw != nil {
		role = fmt.Sprintf("%v", roleRaw)
	}

	agentIDRaw := c.Get("user_id")
	agentID := ""
	if agentIDRaw != nil {
		agentID = fmt.Sprintf("%v", agentIDRaw)
	}

	if err := h.useCase.EscalateToTicket(c.Request().Context(), req.ConversationID, req.Title, req.Description, req.Priority, tenantID, agentID, role); err != nil {
		if strings.HasPrefix(err.Error(), "unauthorized:") {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		if err.Error() == "ticket already exists for this conversation" {
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]string{"status": "ticket created"})
}

// GetTickets godoc
// @Summary      Get Tickets
// @Description  Get a list of tickets
// @Tags         tickets
// @Accept       json
// @Produce      json
// @Param        tenant_id query string false "Tenant ID"
// @Security     BearerAuth
// @Success      200 {array} entity.Ticket
// @Failure      500 {object} map[string]string
// @Router       /tickets [get]
func (h *TicketHandler) GetTickets(c echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		tenantID = c.QueryParam("tenant_id")
	}

	tickets, err := h.useCase.GetTickets(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, tickets)
}

// GetTicket godoc
// @Summary      Get Ticket
// @Description  Get a single ticket by ID
// @Tags         tickets
// @Accept       json
// @Produce      json
// @Param        id path string true "Ticket ID"
// @Security     BearerAuth
// @Success      200 {object} entity.Ticket
// @Failure      404 {object} map[string]string
// @Router       /tickets/{id} [get]
func (h *TicketHandler) GetTicket(c echo.Context) error {
	id := c.Param("id")
	ticket, err := h.useCase.GetTicket(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Ticket not found"})
	}
	return c.JSON(http.StatusOK, ticket)
}

type UpdateTicketRequest struct {
	Status string `json:"status"`
}

// Update godoc
// @Summary      Update Ticket
// @Description  Update ticket status
// @Tags         tickets
// @Accept       json
// @Produce      json
// @Param        id path string true "Ticket ID"
// @Param        request body UpdateTicketRequest true "Update Status"
// @Security     BearerAuth
// @Success      200 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      403 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /tickets/{id} [patch]
func (h *TicketHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var req UpdateTicketRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	role, _ := c.Get("role").(string)
	if err := h.useCase.UpdateStatus(c.Request().Context(), id, req.Status, role); err != nil {
		if err.Error() == "unauthorized: only admin can update ticket status" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}
