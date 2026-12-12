package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "POST Opportunity",
	})
}
