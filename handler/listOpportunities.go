package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

func ListOpportunitiesHandler(context *gin.Context) {
	opportunities := []schemas.Opportunity{}

	if err := db.Find(&opportunities).Error; err != nil {
		sendError(context, http.StatusInternalServerError, "error listing opportunities")
		return
	}

	sendSuccess(context, "list-opportunities", opportunities)
}
