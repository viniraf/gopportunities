package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ShowOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "GET Opportunity",
	})
}

func CreateOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "POST Opportunity",
	})
}

func DeleteOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "DELETE Opportunity",
	})
}

func UpdateOpportunityHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "PUT Opportunity",
	})
}

func ListOpportunitiesHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "GET Opportunities",
	})
}
