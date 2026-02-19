package usecase_test

import (
	"context"
	"sociomile-backend/internal/entity"
	"sociomile-backend/internal/usecase"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockConversationRepo struct {
	mock.Mock
}

func (m *MockConversationRepo) GetByTenantID(ctx context.Context, tenantID string) ([]entity.Conversation, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]entity.Conversation), args.Error(1)
}
func (m *MockConversationRepo) Create(ctx context.Context, c *entity.Conversation) error { return nil }
func (m *MockConversationRepo) Update(ctx context.Context, c *entity.Conversation) error { return nil }
func (m *MockConversationRepo) GetActiveByCustomerID(ctx context.Context, customerID string) (*entity.Conversation, error) {
	return nil, nil
}
func (m *MockConversationRepo) GetByID(ctx context.Context, id string) (*entity.Conversation, error) {
	return nil, nil
}

func TestGetConversations(t *testing.T) {
	mockRepo := new(MockConversationRepo)
	uc := usecase.NewConversationUseCase(mockRepo, nil, nil)

	ctx := context.Background()
	tenantID := "tenant-1"
	expectedConvs := []entity.Conversation{
		{ID: "1", TenantID: tenantID, Status: "new"},
	}

	mockRepo.On("GetByTenantID", ctx, tenantID).Return(expectedConvs, nil)

	result, err := uc.GetConversations(ctx, tenantID)

	assert.NoError(t, err)
	assert.Equal(t, len(expectedConvs), len(result))
	assert.Equal(t, "new", result[0].Status)
	mockRepo.AssertExpectations(t)
}
