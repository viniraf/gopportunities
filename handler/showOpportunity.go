package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

// @BasePath /api/vi

// @Summary Show Opportunity
// @Description Show a job opportunity
// @Tags Opportunities
// Accept json
// @Produce json
// @Param id query string true "Opportunity identification"
// @Success 200 {object} ShowOpportunityResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /opportunity [get]
func ShowOpportunityHandler(context *gin.Context) {
	id := context.Query("id")

	if id == "" {
		sendError(context, http.StatusBadRequest, errParamIsRequired("id", "queryParameter").Error())
		return
	}

	opportunity := schemas.Opportunity{}

	if err := db.First(&opportunity, id).Error; err != nil {
		sendError(context, http.StatusNotFound, "opportunity not found")
	}

	sendSuccess(context, "show-opportunity", opportunity)
}
