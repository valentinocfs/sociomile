package usecase

import (
	"context"
	"errors"
	"fmt"
	"sociomile-backend/internal/entity"
	"sociomile-backend/internal/repository"
	"time"

	"github.com/google/uuid"
)

type TicketUseCase interface {
	EscalateToTicket(ctx context.Context, conversationID, title, description, priority, tenantID, agentID, role string) error
	GetTickets(ctx context.Context, tenantID string) ([]entity.Ticket, error)
	GetTicket(ctx context.Context, id string) (*entity.Ticket, error)
	UpdateStatus(ctx context.Context, ticketID, status, role string) error
	ResolveTicket(ctx context.Context, ticketID, role string) error
}

type ticketUseCase struct {
	ticketRepo repository.TicketRepository
	convRepo   repository.ConversationRepository
}

func NewTicketUseCase(ticketRepo repository.TicketRepository, convRepo repository.ConversationRepository) TicketUseCase {
	return &ticketUseCase{
		ticketRepo: ticketRepo,
		convRepo:   convRepo,
	}
}

func (u *ticketUseCase) EscalateToTicket(ctx context.Context, conversationID, title, description, priority, tenantID, agentID, role string) error {
	if role != "agent" {
		return fmt.Errorf("unauthorized: role '%s' cannot escalate. Only 'agent' role is allowed.", role)
	}

	existingTicket, err := u.ticketRepo.GetByConversationID(ctx, conversationID)
	if err == nil && existingTicket != nil {
		return errors.New("ticket already exists for this conversation")
	}

	conv, err := u.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return err
	}

	ticket := &entity.Ticket{
		ID:              uuid.New().String(),
		TenantID:        tenantID,
		ConversationID:  conversationID,
		AssignedAgentID: getAssignedAgentID(conv.AssignedAgentID, agentID),
		Title:           title,
		Description:     description,
		Priority:        priority,
		Status:          "open",
		CreatedAt:       time.Now(),
	}

	if err := u.ticketRepo.Create(ctx, ticket); err != nil {
		return err
	}

	conv.Status = "escalated_to_ticket"
	conv.UpdatedAt = time.Now()
	return u.convRepo.Update(ctx, conv)
}

func (u *ticketUseCase) GetTickets(ctx context.Context, tenantID string) ([]entity.Ticket, error) {
	return u.ticketRepo.GetByTenantID(ctx, tenantID)
}

func (u *ticketUseCase) GetTicket(ctx context.Context, id string) (*entity.Ticket, error) {
	return u.ticketRepo.GetByID(ctx, id)
}

func (u *ticketUseCase) UpdateStatus(ctx context.Context, ticketID, status, role string) error {
	if role != "admin" {
		return errors.New("unauthorized: only admin can update ticket status")
	}

	ticket, err := u.ticketRepo.GetByID(ctx, ticketID)
	if err != nil {
		return err
	}
	ticket.Status = status
	ticket.UpdatedAt = time.Now()
	return u.ticketRepo.Update(ctx, ticket)
}

func (u *ticketUseCase) ResolveTicket(ctx context.Context, ticketID, role string) error {
	return u.UpdateStatus(ctx, ticketID, "resolved", role)
}
