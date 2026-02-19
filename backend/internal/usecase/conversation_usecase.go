package usecase

import (
	"context"
	"sociomile-backend/internal/entity"
	"sociomile-backend/internal/repository"
	"time"

	"github.com/google/uuid"
)

type ConversationUseCase interface {
	HandleWebhook(ctx context.Context, tenantID, customerExtID, message, channelType string) error
	GetConversations(ctx context.Context, tenantID, status, assignedAgentID string, page, limit int) ([]entity.Conversation, error)
	GetMessages(ctx context.Context, conversationID string) ([]entity.Message, error)
	Reply(ctx context.Context, conversationID, content, agentID string) error
	AssignAgent(ctx context.Context, conversationID, agentID string) error
	CloseConversation(ctx context.Context, conversationID string) error
	GetConversation(ctx context.Context, conversationID string) (*entity.Conversation, error)
}

type conversationUseCase struct {
	convRepo repository.ConversationRepository
	msgRepo  repository.MessageRepository
	custRepo repository.CustomerRepository
}

func NewConversationUseCase(
	convRepo repository.ConversationRepository,
	msgRepo repository.MessageRepository,
	custRepo repository.CustomerRepository,
) ConversationUseCase {
	return &conversationUseCase{
		convRepo: convRepo,
		msgRepo:  msgRepo,
		custRepo: custRepo,
	}
}

func (u *conversationUseCase) HandleWebhook(ctx context.Context, tenantID, customerExtID, message, channelType string) error {
	cust, err := u.custRepo.GetByExternalID(ctx, tenantID, customerExtID)
	if err != nil {
		cust = &entity.Customer{
			ID:          uuid.New().String(),
			TenantID:    tenantID,
			ExternalID:  customerExtID,
			Name:        "Customer " + customerExtID,
			ChannelType: channelType,
		}
		if err := u.custRepo.Create(ctx, cust); err != nil {
			return err
		}
	}

	conv, err := u.convRepo.GetActiveByCustomerID(ctx, cust.ID)
	if err != nil {
		conv = &entity.Conversation{
			ID:         uuid.New().String(),
			TenantID:   tenantID,
			CustomerID: cust.ID,
			Status:     "open",
			CreatedAt:  time.Now(),
		}
		if err := u.convRepo.Create(ctx, conv); err != nil {
			return err
		}
	}

	msg := &entity.Message{
		ID:             uuid.New().String(),
		ConversationID: conv.ID,
		SenderType:     "customer",
		Content:        message,
		CreatedAt:      time.Now(),
	}
	if err := u.msgRepo.Create(ctx, msg); err != nil {
		return err
	}

	return nil
}

func (u *conversationUseCase) GetConversations(ctx context.Context, tenantID, status, assignedAgentID string, page, limit int) ([]entity.Conversation, error) {
	filter := repository.ConversationFilter{
		TenantID:        tenantID,
		Status:          status,
		AssignedAgentID: assignedAgentID,
		Page:            page,
		Limit:           limit,
	}
	return u.convRepo.GetByTenantID(ctx, filter)
}

func (u *conversationUseCase) GetMessages(ctx context.Context, conversationID string) ([]entity.Message, error) {
	return u.msgRepo.GetByConversationID(ctx, conversationID)
}

func (u *conversationUseCase) Reply(ctx context.Context, conversationID, content, agentID string) error {
	conv, err := u.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return err
	}

	msg := &entity.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		SenderType:     "agent",
		Content:        content,
		CreatedAt:      time.Now(),
	}
	if err := u.msgRepo.Create(ctx, msg); err != nil {
		return err
	}

	if conv.Status == "open" {
		conv.AssignedAgentID = &agentID
		conv.Status = "assigned"
	}

	conv.UpdatedAt = time.Now()

	if err := u.convRepo.Update(ctx, conv); err != nil {
		return err
	}
	return nil
}

func (u *conversationUseCase) AssignAgent(ctx context.Context, conversationID, agentID string) error {
	conv, err := u.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return err
	}

	conv.AssignedAgentID = &agentID
	conv.Status = "assigned"
	conv.UpdatedAt = time.Now()

	return u.convRepo.Update(ctx, conv)
}

func (u *conversationUseCase) CloseConversation(ctx context.Context, conversationID string) error {
	conv, err := u.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return err
	}
	conv.Status = "closed"
	conv.UpdatedAt = time.Now()
	return u.convRepo.Update(ctx, conv)
}

func (u *conversationUseCase) GetConversation(ctx context.Context, conversationID string) (*entity.Conversation, error) {
	return u.convRepo.GetByID(ctx, conversationID)
}
