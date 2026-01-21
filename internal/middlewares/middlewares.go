package middlewares

import (
	"net/http"
	"strconv"

	"data-server/internal/security"
	"data-server/internal/usecase"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(c *gin.Context) {
	token := c.Request.Header.Get("Authorization")
	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not Authorized"})
		return
	}

	userId, err := security.VerifyToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not Authorized"})
		return
	}

	c.Set("userId", userId)
	c.Next()
}

func EventOwnerMiddleware(eventUseCase usecase.EventUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}

		event, err := eventUseCase.GetByID(c.Request.Context(), eventID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}

		userId := c.GetInt64("userId")
		if event.UserID != userId {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Not authorized to modify this event"})
			return
		}

		c.Next()
	}
}
