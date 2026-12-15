package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

// @BasePath /api/vi

// @Summary Update Opportunity
// @Description Update a job opportunity
// @Tags Opportunities
// Accept json
// @Produce json
// @Param id query string true "Opportunity Identification"
// @Param opportunity body UpdateOpportunityRequest true "Opportunity data to Update"
// @Sucess 200 {object} UpdateOpportunityResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /opportunity [put]
func UpdateOpportunityHandler(context *gin.Context) {

	request := UpdateOpportunityRequest{}

	context.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errf("validation error: %v", err.Error())
		sendError(context, http.StatusBadRequest, err.Error())
		return
	}

	id := context.Query("id")

	if id == "" {
		sendError(context, http.StatusBadRequest, errParamIsRequired("id", "queryParameter").Error())
		return
	}

	opportunity := schemas.Opportunity{}

	if err := db.First(&opportunity, id).Error; err != nil {
		sendError(context, http.StatusNotFound, "opportunity not found")
		return
	}

	// Update opportunity

	if request.Role != "" {
		opportunity.Role = request.Role
	}

	if request.Company != "" {
		opportunity.Company = request.Company
	}

	if request.Location != "" {
		opportunity.Location = request.Location
	}

	if request.Remote != nil {
		opportunity.Remote = *request.Remote
	}

	if request.Link != "" {
		opportunity.Link = request.Link
	}

	if request.Salary > 0 {
		opportunity.Salary = request.Salary
	}

	// Save Opportunity
	if err := db.Save(&opportunity).Error; err != nil {
		logger.Errf("error updating opening: %v", err.Error())
		sendError(context, http.StatusInternalServerError, "error updating opportunity")
		return
	}

	sendSuccess(context, "update-opportunity", opportunity)
}
