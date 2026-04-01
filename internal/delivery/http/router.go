package http

import (
	"salestracker/internal/repository"
	"salestracker/internal/service"

	"github.com/wb-go/wbf/ginext"
)

type Dependencies struct {
	DB               repository.Pinger
	ItemService      service.ItemService
	AnalyticsService service.AnalyticsService
	ExportService    service.ExportService
}

func NewRouter(deps Dependencies) *ginext.Engine {
	itemsHandler := newItemsHandler(deps.ItemService, deps.ExportService)
	analyticsHandler := newAnalyticsHandler(deps.AnalyticsService)

	router := ginext.New("")
	router.Use(ginext.Recovery())

	items := router.Group("/api/items")
	items.POST("", itemsHandler.CreateItem)
	items.GET("", itemsHandler.ListItems)
	items.PUT("/:id", itemsHandler.UpdateItem)
	items.DELETE("/:id", itemsHandler.DeleteItem)
	items.GET("/export.csv", itemsHandler.ExportItemsCSV)

	analytics := router.Group("/api/analytics")
	analytics.GET("", analyticsHandler.GetAnalytics)
	analytics.GET("/grouped", analyticsHandler.GetGroupedAnalytics)

	return router
}
