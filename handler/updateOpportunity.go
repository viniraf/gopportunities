package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func UpdateOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "PUT Opportunity",
	})
}
