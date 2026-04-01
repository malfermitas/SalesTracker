package http

import (
	"net/http"
	"time"

	"github.com/wb-go/wbf/ginext"

	"salestracker/internal/service"
)

type analyticsHandler struct {
	analyticsService service.AnalyticsService
}

func newAnalyticsHandler(analyticsService service.AnalyticsService) AnalyticsHandler {
	return &analyticsHandler{analyticsService: analyticsService}
}

func (h *analyticsHandler) GetAnalytics(ctx *ginext.Context) {
	if h.analyticsService == nil {
		notImplemented(ctx, "analytics summary")
		return
	}

	input, err := parseAnalyticsInput(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	summary, err := h.analyticsService.GetSummary(ctx.Request.Context(), input)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, AnalyticsSummaryResponse{
		Sum:    summary.Sum,
		Avg:    summary.Avg,
		Count:  summary.Count,
		Median: summary.Median,
		P90:    summary.P90,
	})
}

func (h *analyticsHandler) GetGroupedAnalytics(ctx *ginext.Context) {
	if h.analyticsService == nil {
		notImplemented(ctx, "grouped analytics")
		return
	}

	input, err := parseGroupedAnalyticsInput(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	points, err := h.analyticsService.GetGrouped(ctx.Request.Context(), input)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	response := make([]GroupedAnalyticsPointResponse, 0, len(points))
	for _, point := range points {
		response = append(response, GroupedAnalyticsPointResponse{
			Bucket: point.Bucket.Format(time.RFC3339),
			Label:  point.Label,
			Sum:    point.Sum,
			Avg:    point.Avg,
			Count:  point.Count,
		})
	}

	ctx.JSON(http.StatusOK, response)
}
