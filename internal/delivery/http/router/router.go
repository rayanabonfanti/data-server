package router

import (
	"data-server/internal/delivery/http/handler"
	"data-server/internal/middlewares"
	"data-server/internal/usecase"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	eventHandler *handler.EventHandler,
	userHandler *handler.UserHandler,
	eventUseCase usecase.EventUseCase,
) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		events := api.Group("/events")
		events.Use(middlewares.AuthMiddleware)
		{
			events.GET("", eventHandler.GetAll)
			events.GET("/:id", eventHandler.GetByID)
			events.POST("", eventHandler.Create)
			events.PUT("/:id", middlewares.EventOwnerMiddleware(eventUseCase), eventHandler.Update)
			events.DELETE("/:id", middlewares.EventOwnerMiddleware(eventUseCase), eventHandler.Delete)
		}

		api.POST("/signup", userHandler.Signup)
		api.POST("/login", userHandler.Login)
	}

	return router
}
