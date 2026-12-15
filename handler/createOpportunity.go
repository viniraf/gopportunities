package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viniraf/gopportunities/schemas"
)

func CreateOpportunityHandler(context *gin.Context) {

	request := CreateOpportunityRequest{}

	context.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errf("validation error: %v", err.Error())
		sendError(context, http.StatusBadRequest, err.Error())
		return
	}

	opportunity := schemas.Opportunity{
		Role:     request.Role,
		Company:  request.Company,
		Location: request.Location,
		Remote:   *request.Remote,
		Link:     request.Link,
		Salary:   request.Salary,
	}

	if err := db.Create(&opportunity).Error; err != nil {
		logger.Errf("error creating opportunity %v", err.Error())
		sendError(context, http.StatusInternalServerError, "error creating opportunity on database")
		return
	}

	sendSuccess(context, "create-opportunity", opportunity)
}
