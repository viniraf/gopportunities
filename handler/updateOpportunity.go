package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

func UpdateOpportunityHandler(context *gin.Context) {

	request := UpdateOportunityRequest{}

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
