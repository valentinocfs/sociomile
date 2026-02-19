package entity

import (
	"time"

	"gorm.io/gorm"
)

type Tenant struct {
	ID        string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type User struct {
	ID        string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TenantID  string         `gorm:"size:36;not null;index" json:"tenant_id"`
	Email     string         `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Password  string         `gorm:"size:255;not null" json:"-"`
	Name      string         `gorm:"size:255" json:"name"`
	Role      string         `gorm:"size:50;default:'agent'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Customer struct {
	ID          string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TenantID    string         `gorm:"size:36;not null;index" json:"tenant_id"`
	ExternalID  string         `gorm:"size:255;not null" json:"external_id"`
	Name        string         `gorm:"size:255" json:"name"`
	ChannelType string         `gorm:"size:50;not null" json:"channel_type"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Conversation struct {
	ID              string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TenantID        string         `gorm:"size:36;not null;index" json:"tenant_id"`
	CustomerID      string         `gorm:"size:36;not null;index" json:"customer_id"`
	AssignedAgentID *string        `gorm:"size:36;index" json:"assigned_agent_id"`
	Status          string         `gorm:"size:50;default:'new'" json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

type Message struct {
	ID             string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ConversationID string    `gorm:"size:36;not null;index" json:"conversation_id"`
	SenderType     string    `gorm:"size:50;not null" json:"sender_type"`
	Content        string    `gorm:"type:text" json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type Ticket struct {
	ID              string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TenantID        string         `gorm:"size:36;not null;index" json:"tenant_id"`
	ConversationID  string         `gorm:"size:36;not null;index" json:"conversation_id"`
	AssignedAgentID *string        `gorm:"size:36;index" json:"assigned_agent_id"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	Status          string         `gorm:"size:50;default:'open'" json:"status"`
	Priority        string         `gorm:"size:50;default:'medium'" json:"priority"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
