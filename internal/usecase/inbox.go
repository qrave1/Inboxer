package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/qrave1/Inboxer/internal/application/clock"
	"github.com/qrave1/Inboxer/internal/models"
	"github.com/qrave1/Inboxer/internal/usecase/rule"
)

// InboxRepository defines the interface for inbox item operations.
type InboxRepository interface {
	SaveItem(item *models.InboxItem) error
	GetItem(id string) (*models.InboxItem, error)
	ListItems(userID int64, limit int) ([]*models.InboxItem, error)
	UpdateItem(item *models.InboxItem) error
	UpdateRemindAt(id string, remindAt time.Time) error
	DeleteItem(id string) error
}

// InboxUseCase handles business logic for inbox items.
type InboxUseCase struct {
	repo  InboxRepository
	clock *clock.Clock
}

// NewInboxUseCase creates a new InboxUseCase instance.
func NewInboxUseCase(repo InboxRepository, clock *clock.Clock) *InboxUseCase {
	return &InboxUseCase{
		repo:  repo,
		clock: clock,
	}
}

// CreateItem creates a new inbox item.
func (uc *InboxUseCase) CreateItem(ctx context.Context, item *models.InboxItem) error {
	if item.Text == "" {
		return fmt.Errorf("text cannot be empty")
	}
	if item.UserID == 0 {
		return fmt.Errorf("user_id cannot be zero")
	}
	if item.Status == "" {
		item.Status = "active"
	}

	return uc.repo.SaveItem(item)
}

// GetItem retrieves an inbox item by ID.
func (uc *InboxUseCase) GetItem(ctx context.Context, id string) (*models.InboxItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}

	return uc.repo.GetItem(id)
}

// ListItems retrieves a list of inbox items for a user.
func (uc *InboxUseCase) ListItems(ctx context.Context, userID int64, limit int) ([]*models.InboxItem, error) {
	if userID == 0 {
		return nil, fmt.Errorf("user_id cannot be zero")
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return uc.repo.ListItems(userID, limit)
}

// UpdateCategory updates the category of an inbox item.
func (uc *InboxUseCase) UpdateCategory(ctx context.Context, id string, category string) (*models.InboxItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}
	if category == "" {
		return nil, fmt.Errorf("category cannot be empty")
	}

	item, err := uc.repo.GetItem(id)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	item.Category = category
	if err := uc.repo.UpdateItem(item); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

// UpdateText updates the text of an inbox item.
func (uc *InboxUseCase) UpdateText(ctx context.Context, id string, text string) (*models.InboxItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	item, err := uc.repo.GetItem(id)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	item.Text = text
	if err := uc.repo.UpdateItem(item); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

// UpdateStatus updates the status of an inbox item.
func (uc *InboxUseCase) UpdateStatus(ctx context.Context, id string, status string) (*models.InboxItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}
	if status == "" {
		return nil, fmt.Errorf("status cannot be empty")
	}

	item, err := uc.repo.GetItem(id)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	item.Status = status
	if err := uc.repo.UpdateItem(item); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

func (uc *InboxUseCase) UpdateRemindAt(ctx context.Context, id string, remindAt time.Time) (*models.InboxItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}

	item, err := uc.repo.GetItem(id)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	item.RemindAt = &remindAt
	if err := uc.repo.UpdateItem(item); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

// DeleteItem deletes an inbox item.
func (uc *InboxUseCase) DeleteItem(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if err := uc.repo.DeleteItem(id); err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	return nil
}

// CreateItemWithRules creates a new inbox item with rule processing.
func (uc *InboxUseCase) CreateItemWithRules(ctx context.Context, userID int64, text string, ruleEngine *rule.Engine) (*models.InboxItem, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}
	if userID == 0 {
		return nil, fmt.Errorf("user_id cannot be zero")
	}

	result := ruleEngine.Process(text)

	item := &models.InboxItem{
		ID:        uuid.New().String(),
		UserID:    userID,
		Text:      text,
		Category:  result.Category,
		CreatedAt: uc.clock.Now(),
		Status:    "active",
		RemindAt:  result.RemindAt,
	}

	if err := uc.repo.SaveItem(item); err != nil {
		return nil, fmt.Errorf("save item: %w", err)
	}

	return item, nil
}
