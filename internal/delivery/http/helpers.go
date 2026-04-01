package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/wb-go/wbf/ginext"

	"salestracker/internal/domain"
	"salestracker/internal/service"
)

func notImplemented(ctx *ginext.Context, feature string) {
	ctx.JSON(http.StatusNotImplemented, ginext.H{
		"error":   "not implemented",
		"feature": feature,
	})
}

func writeServiceError(ctx *ginext.Context, err error) {
	if err == nil {
		return
	}

	if errors.Is(err, service.ErrInvalidInput) {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	if errors.Is(err, service.ErrNotFound) {
		ctx.JSON(http.StatusNotFound, ginext.H{"error": err.Error()})
		return
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		ctx.JSON(http.StatusGatewayTimeout, ginext.H{"error": "request timeout"})
		return
	}

	ctx.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
}

func parseListItemsInput(ctx *ginext.Context) (service.ListItemsInput, error) {
	from, err := parseOptionalTime(ctx.Query("from"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid from: %w", err)
	}

	to, err := parseOptionalTime(ctx.Query("to"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid to: %w", err)
	}

	itemType, err := parseOptionalItemType(ctx)
	if err != nil {
		return service.ListItemsInput{}, err
	}

	minAmount, err := parseOptionalFloat64(ctx.Query("min_amount"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid min_amount: %w", err)
	}

	maxAmount, err := parseOptionalFloat64(ctx.Query("max_amount"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid max_amount: %w", err)
	}

	limit, err := parseOptionalInt(ctx.DefaultQuery("limit", "100"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid limit: %w", err)
	}

	offset, err := parseOptionalInt(ctx.DefaultQuery("offset", "0"))
	if err != nil {
		return service.ListItemsInput{}, fmt.Errorf("invalid offset: %w", err)
	}

	if limit < 1 || limit > 1000 {
		return service.ListItemsInput{}, errors.New("limit must be in range [1..1000]")
	}

	if offset < 0 {
		return service.ListItemsInput{}, errors.New("offset must be >= 0")
	}

	sortBy := strings.TrimSpace(ctx.DefaultQuery("sort_by", "occurred_at"))
	if sortBy == "" {
		sortBy = "occurred_at"
	}

	sortOrder, err := parseSortOrder(ctx.DefaultQuery("order", string(domain.SortOrderDesc)))
	if err != nil {
		return service.ListItemsInput{}, err
	}

	return service.ListItemsInput{
		From:      from,
		To:        to,
		Type:      itemType,
		Category:  parseOptionalString(ctx.Query("category")),
		MinAmount: minAmount,
		MaxAmount: maxAmount,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     limit,
		Offset:    offset,
	}, nil
}

func parseAnalyticsInput(ctx *ginext.Context) (service.GetAnalyticsInput, error) {
	from, err := parseOptionalTime(ctx.Query("from"))
	if err != nil {
		return service.GetAnalyticsInput{}, fmt.Errorf("invalid from: %w", err)
	}

	to, err := parseOptionalTime(ctx.Query("to"))
	if err != nil {
		return service.GetAnalyticsInput{}, fmt.Errorf("invalid to: %w", err)
	}

	itemType, err := parseOptionalItemType(ctx)
	if err != nil {
		return service.GetAnalyticsInput{}, err
	}

	return service.GetAnalyticsInput{
		From:     from,
		To:       to,
		Type:     itemType,
		Category: parseOptionalString(ctx.Query("category")),
	}, nil
}

func parseGroupedAnalyticsInput(ctx *ginext.Context) (service.GetGroupedAnalyticsInput, error) {
	base, err := parseAnalyticsInput(ctx)
	if err != nil {
		return service.GetGroupedAnalyticsInput{}, err
	}

	groupBy, err := parseGroupBy(ctx.DefaultQuery("group_by", string(domain.GroupByDay)))
	if err != nil {
		return service.GetGroupedAnalyticsInput{}, err
	}

	return service.GetGroupedAnalyticsInput{
		GetAnalyticsInput: base,
		GroupBy:           groupBy,
	}, nil
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}

	return id, nil
}

func toItemResponse(item *domain.Item) ItemResponse {
	if item == nil {
		return ItemResponse{}
	}

	return ItemResponse{
		ID:          item.ID,
		Type:        string(item.Type),
		Amount:      item.Amount,
		OccurredAt:  item.OccurredAt,
		Category:    item.Category,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func parseOptionalTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	v, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

type itemTypeQuery struct {
	Type string `form:"type" binding:"omitempty,oneof=income expense"`
}

func parseOptionalItemType(ctx *ginext.Context) (*domain.ItemType, error) {
	var query itemTypeQuery
	if err := binding.MapFormWithTag(&query, ctx.Request.URL.Query(), "form"); err != nil {
		return nil, errors.New("type must be one of: income, expense")
	}

	query.Type = strings.TrimSpace(query.Type)
	if query.Type == "" {
		return nil, nil
	}

	v := domain.ItemType(query.Type)
	return &v, nil
}

func parseOptionalFloat64(raw string) (*float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

func parseOptionalInt(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	return v, nil
}

func parseOptionalString(raw string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	return &raw
}

func parseSortOrder(raw string) (domain.SortOrder, error) {
	v := domain.SortOrder(strings.ToLower(strings.TrimSpace(raw)))
	if v == "" {
		v = domain.SortOrderDesc
	}

	if v != domain.SortOrderAsc && v != domain.SortOrderDesc {
		return "", errors.New("order must be one of: asc, desc")
	}

	return v, nil
}

func parseGroupBy(raw string) (domain.GroupBy, error) {
	v := domain.GroupBy(strings.ToLower(strings.TrimSpace(raw)))
	if v == "" {
		v = domain.GroupByDay
	}

	if v != domain.GroupByDay && v != domain.GroupByWeek && v != domain.GroupByMonth && v != domain.GroupByCategory {
		return "", errors.New("group_by must be one of: day, week, month, category")
	}

	return v, nil
}
