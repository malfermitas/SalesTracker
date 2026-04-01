package http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/wb-go/wbf/ginext"

	"salestracker/internal/domain"
	"salestracker/internal/service"
)

type itemsHandler struct {
	itemService   service.ItemService
	exportService service.ExportService
}

func newItemsHandler(itemService service.ItemService, exportService service.ExportService) ItemsHandler {
	return &itemsHandler{
		itemService:   itemService,
		exportService: exportService,
	}
}

func (h *itemsHandler) CreateItem(ctx *ginext.Context) {
	if h.itemService == nil {
		notImplemented(ctx, "create item")
		return
	}

	var req CreateItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}

	item, err := h.itemService.Create(ctx.Request.Context(), service.CreateItemInput{
		Type:        domain.ItemType(req.Type),
		Amount:      req.Amount,
		OccurredAt:  req.OccurredAt,
		Category:    strings.TrimSpace(req.Category),
		Description: strings.TrimSpace(req.Description),
	})
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, toItemResponse(item))
}

func (h *itemsHandler) ListItems(ctx *ginext.Context) {
	if h.itemService == nil {
		notImplemented(ctx, "list items")
		return
	}

	input, err := parseListItemsInput(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	items, err := h.itemService.List(ctx.Request.Context(), input)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	response := ListItemsResponse{Items: make([]ItemResponse, 0, len(items))}
	for _, item := range items {
		response.Items = append(response.Items, toItemResponse(item))
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *itemsHandler) UpdateItem(ctx *ginext.Context) {
	if h.itemService == nil {
		notImplemented(ctx, "update item")
		return
	}

	id, err := parseID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	var req UpdateItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}

	item, err := h.itemService.Update(ctx.Request.Context(), service.UpdateItemInput{
		ID:          id,
		Type:        domain.ItemType(req.Type),
		Amount:      req.Amount,
		OccurredAt:  req.OccurredAt,
		Category:    strings.TrimSpace(req.Category),
		Description: strings.TrimSpace(req.Description),
	})
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, toItemResponse(item))
}

func (h *itemsHandler) DeleteItem(ctx *ginext.Context) {
	if h.itemService == nil {
		notImplemented(ctx, "delete item")
		return
	}

	id, err := parseID(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	if err := h.itemService.Delete(ctx.Request.Context(), id); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

func (h *itemsHandler) ExportItemsCSV(ctx *ginext.Context) {
	if h.exportService == nil {
		notImplemented(ctx, "export csv")
		return
	}

	input, err := parseListItemsInput(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	ctx.Header("Content-Type", "text/csv")
	ctx.Header("Content-Disposition", `attachment; filename="items.csv"`)

	if err := h.exportService.ExportItemsCSV(ctx.Request.Context(), ctx.Writer, input); err != nil {
		writeServiceError(ctx, fmt.Errorf("export csv: %w", err))
		return
	}
}
