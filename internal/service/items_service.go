package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"salestracker/internal/domain"
	"salestracker/internal/repository"

	"github.com/jackc/pgx/v5"
)

type itemsService struct {
	itemRepository repository.ItemRepository
}

const timeLayoutRFC3339 = time.RFC3339

func NewItemService(itemRepository repository.ItemRepository) ItemService {
	return &itemsService{itemRepository: itemRepository}
}

func (s *itemsService) Create(ctx context.Context, input CreateItemInput) (*domain.Item, error) {
	input.Category = strings.TrimSpace(input.Category)
	input.Description = strings.TrimSpace(input.Description)
	if err := validateInput(input); err != nil {
		return nil, err
	}

	item := &domain.Item{
		Type:        input.Type,
		Amount:      input.Amount,
		OccurredAt:  input.OccurredAt.UTC(),
		Category:    input.Category,
		Description: input.Description,
	}

	if err := s.itemRepository.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	return item, nil
}

func (s *itemsService) GetByID(ctx context.Context, id int64) (*domain.Item, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	item, err := s.itemRepository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return item, nil
}

func (s *itemsService) List(ctx context.Context, input ListItemsInput) ([]*domain.Item, error) {
	if err := validateInput(input); err != nil {
		return nil, err
	}

	items, err := s.itemRepository.List(ctx, toItemFilter(input))
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	return items, nil
}

func (s *itemsService) Update(ctx context.Context, input UpdateItemInput) (*domain.Item, error) {
	input.Category = strings.TrimSpace(input.Category)
	input.Description = strings.TrimSpace(input.Description)
	if err := validateInput(input); err != nil {
		return nil, err
	}

	item := &domain.Item{
		ID:          input.ID,
		Type:        input.Type,
		Amount:      input.Amount,
		OccurredAt:  input.OccurredAt.UTC(),
		Category:    input.Category,
		Description: input.Description,
	}

	if err := s.itemRepository.Update(ctx, item); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

func (s *itemsService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	if _, err := s.GetByID(ctx, id); err != nil {
		return err
	}

	if err := s.itemRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	return nil
}
func toItemFilter(input ListItemsInput) domain.ItemFilter {
	return domain.ItemFilter{
		From:      input.From,
		To:        input.To,
		Type:      input.Type,
		Category:  input.Category,
		MinAmount: input.MinAmount,
		MaxAmount: input.MaxAmount,
		SortBy:    input.SortBy,
		SortOrder: input.SortOrder,
		Limit:     input.Limit,
		Offset:    input.Offset,
	}
}
