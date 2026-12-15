package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

// @BasePath /api/vi

// @Summary List Opportunities
// @Description List all job opportunities
// @Tags Opportunities
// Accept json
// @Produce json
// @Success 200 {object} ListOpportunitiesResponse
// @Failure 500 {object} ErrorResponse
// @Router /opportunities [get]
func ListOpportunitiesHandler(context *gin.Context) {
	opportunities := []schemas.Opportunity{}

	if err := db.Find(&opportunities).Error; err != nil {
		sendError(context, http.StatusInternalServerError, "error listing opportunities")
		return
	}

	sendSuccess(context, "list-opportunities", opportunities)
}
