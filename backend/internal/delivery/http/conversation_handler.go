package handler

import (
	"fmt"
	"net/http"
	"sociomile-backend/internal/usecase"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ConversationHandler struct {
	useCase usecase.ConversationUseCase
}

func NewConversationHandler(e *echo.Echo, protected *echo.Group, useCase usecase.ConversationUseCase) {
	handler := &ConversationHandler{
		useCase: useCase,
	}
	e.POST("/channel/webhook", handler.Webhook)

	protected.GET("/conversations", handler.GetConversations)
	protected.GET("/conversations/:id/messages", handler.GetMessages)
	protected.POST("/conversations/:id/reply", handler.Reply)
	protected.PATCH("/conversations/:id/assign", handler.AssignAgent)
	protected.POST("/conversations/:id/close", handler.CloseConversation)
	protected.GET("/conversations/:id", handler.GetConversation)
}

type WebhookRequest struct {
	TenantID   string `json:"tenant_id"`
	CustomerID string `json:"customer_external_id"`
	Message    string `json:"message"`
	Channel    string `json:"channel"`
}

func (h *ConversationHandler) Webhook(c echo.Context) error {
	var req WebhookRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	channel := req.Channel
	if channel == "" {
		channel = "whatsapp"
	}

	if err := h.useCase.HandleWebhook(c.Request().Context(), req.TenantID, req.CustomerID, req.Message, channel); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "received"})
}

// GetConversations godoc
// @Summary      Get Conversations
// @Description  Get a list of conversations filtering by tenant, status and agent
// @Tags         conversations
// @Accept       json
// @Produce      json
// @Param        tenant_id query string false "Tenant ID"
// @Param        status query string false "Status"
// @Param        assigned_agent_id query string false "Agent ID"
// @Param        page query int false "Page number"
// @Param        limit query int false "Items per page"
// @Security     BearerAuth
// @Success      200 {array} entity.Conversation
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /conversations [get]
func (h *ConversationHandler) GetConversations(c echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		tenantID = c.QueryParam("tenant_id")
	}

	if tenantID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Missing tenant_id"})
	}

	status := c.QueryParam("status")
	assignedAgentID := c.QueryParam("assigned_agent_id")
	pageParam := c.QueryParam("page")
	limitParam := c.QueryParam("limit")

	page, _ := strconv.Atoi(pageParam)
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(limitParam)
	if limit < 1 {
		limit = 20
	}

	convs, err := h.useCase.GetConversations(c.Request().Context(), tenantID, status, assignedAgentID, page, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, convs)
}

func (h *ConversationHandler) GetMessages(c echo.Context) error {
	id := c.Param("id")
	msgs, err := h.useCase.GetMessages(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, msgs)
}

type ReplyRequest struct {
	Content string `json:"content"`
	AgentID string `json:"agent_id"`
}

// Reply godoc
// @Summary      Reply to Conversation
// @Description  Send a reply to a conversation
// @Tags         conversations
// @Accept       json
// @Produce      json
// @Param        id path string true "Conversation ID"
// @Param        request body ReplyRequest true "Reply Content"
// @Security     BearerAuth
// @Success      200 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /conversations/{id}/reply [post]
func (h *ConversationHandler) Reply(c echo.Context) error {
	id := c.Param("id")
	var req ReplyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if req.AgentID == "" {
		rawUserID := c.Get("user_id")
		if rawUserID != nil {
			req.AgentID = fmt.Sprintf("%v", rawUserID)
		}
	}

	fmt.Printf("[DEBUG] Reply: UserID from Context='%v', ReqAgentID='%s'\n", c.Get("user_id"), req.AgentID)

	if err := h.useCase.Reply(c.Request().Context(), id, req.Content, req.AgentID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "sent"})
}

type AssignRequest struct {
	AgentID string `json:"agent_id"`
}

// AssignAgent godoc
// @Summary      Assign Agent to Conversation
// @Description  Assign an agent to a conversation
// @Tags         conversations
// @Accept       json
// @Produce      json
// @Param        id path string true "Conversation ID"
// @Param        request body AssignRequest true "Agent ID"
// @Security     BearerAuth
// @Success      200 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /conversations/{id}/assign [patch]
func (h *ConversationHandler) AssignAgent(c echo.Context) error {
	id := c.Param("id")
	var req AssignRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if err := h.useCase.AssignAgent(c.Request().Context(), id, req.AgentID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "assigned"})
}

// CloseConversation godoc
// @Summary      Close Conversation
// @Description  Close a conversation
// @Tags         conversations
// @Accept       json
// @Produce      json
// @Param        id path string true "Conversation ID"
// @Security     BearerAuth
// @Success      200 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /conversations/{id}/close [post]
func (h *ConversationHandler) CloseConversation(c echo.Context) error {
	id := c.Param("id")
	if err := h.useCase.CloseConversation(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "closed"})
}

func (h *ConversationHandler) GetConversation(c echo.Context) error {
	id := c.Param("id")
	conv, err := h.useCase.GetConversation(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Conversation not found"})
	}
	return c.JSON(http.StatusOK, conv)
}
