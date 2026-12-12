package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		v1.GET("/opportunity", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "GET Opportunity",
			})
		})
		v1.POST("/opportunity", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "POST Opportunity",
			})
		})
		v1.DELETE("/opportunity", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "DELETE Opportunity",
			})
		})
		v1.PUT("/opportunity", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "PUT Opportunity",
			})
		})
		v1.GET("/opportunities", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "GET Opportunities",
			})
		})
	}
}
