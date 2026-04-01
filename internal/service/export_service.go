package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"salestracker/internal/repository"
)

type exportService struct {
	itemRepository repository.ItemRepository
}

func NewExportService(itemRepository repository.ItemRepository) ExportService {
	return &exportService{itemRepository: itemRepository}
}

func (s *exportService) ExportItemsCSV(ctx context.Context, dst io.Writer, input ListItemsInput) error {
	if err := validateInput(input); err != nil {
		return err
	}

	items, err := s.itemRepository.List(ctx, toItemFilter(input))
	if err != nil {
		return fmt.Errorf("list items for csv export: %w", err)
	}

	writer := csv.NewWriter(dst)
	defer writer.Flush()

	if err := writer.Write([]string{"id", "type", "amount", "occurred_at", "category", "description", "created_at", "updated_at"}); err != nil {
		return fmt.Errorf("write csv header: %w", err)
	}

	for _, item := range items {
		record := []string{
			strconv.FormatInt(item.ID, 10),
			string(item.Type),
			strconv.FormatFloat(item.Amount, 'f', 2, 64),
			item.OccurredAt.Format(timeLayoutRFC3339),
			item.Category,
			item.Description,
			item.CreatedAt.Format(timeLayoutRFC3339),
			item.UpdatedAt.Format(timeLayoutRFC3339),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write csv row: %w", err)
		}
	}

	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush csv writer: %w", err)
	}

	return nil
}
