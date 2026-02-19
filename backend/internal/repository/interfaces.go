package repository

import (
	"context"
	"sociomile-backend/internal/entity"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
}

type CustomerRepository interface {
	GetByExternalID(ctx context.Context, tenantID, externalID string) (*entity.Customer, error)
	Create(ctx context.Context, customer *entity.Customer) error
}

type ConversationFilter struct {
	TenantID        string
	Status          string
	AssignedAgentID string
	Page            int
	Limit           int
}

type ConversationRepository interface {
	Create(ctx context.Context, conv *entity.Conversation) error
	GetByTenantID(ctx context.Context, filter ConversationFilter) ([]entity.Conversation, error)
	GetActiveByCustomerID(ctx context.Context, customerID string) (*entity.Conversation, error)
	GetByID(ctx context.Context, id string) (*entity.Conversation, error)
	Update(ctx context.Context, conv *entity.Conversation) error
}

type MessageRepository interface {
	Create(ctx context.Context, msg *entity.Message) error
	GetByConversationID(ctx context.Context, conversationID string) ([]entity.Message, error)
}

type TicketRepository interface {
	Create(ctx context.Context, ticket *entity.Ticket) error
	GetByConversationID(ctx context.Context, conversationID string) (*entity.Ticket, error)
	GetByTenantID(ctx context.Context, tenantID string) ([]entity.Ticket, error)
	GetByID(ctx context.Context, id string) (*entity.Ticket, error)
	Update(ctx context.Context, ticket *entity.Ticket) error
}

type AnalyticsRepository interface {
	GetAverageResponseTime(ctx context.Context, tenantID string) (float64, error)
	GetAgentProductivity(ctx context.Context, tenantID string) (map[string]int, error)
}
