package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListOpportunitiesHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "GET Opportunities",
	})
}
