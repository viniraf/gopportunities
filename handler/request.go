package handler

import "fmt"

func errParamIsRequired(name, typ string) error {
	return fmt.Errorf("param: %s (type: %s) is required", name, typ)
}

// CreateOpportunity
type CreateOpportunityRequest struct {
	Role     string `json:"role" example:"Go Developer"`
	Company  string `json:"company" example:"Example Company"`
	Location string `json:"location" example:"Remote"`
	Remote   *bool  `json:"remote" example:"true"`
	Link     string `json:"link" example:"https://example.com/jobs/go"`
	Salary   int64  `json:"salary" example:"8000"`
}

func (r *CreateOpportunityRequest) Validate() error {

	if r.Role == "" && r.Company == "" && r.Location == "" && r.Remote == nil && r.Link == "" && r.Salary <= 0 {
		return fmt.Errorf("request body is empty or malformed")
	}

	if r.Role == "" {
		return errParamIsRequired("role", "string")
	}

	if r.Company == "" {
		return errParamIsRequired("company", "string")
	}

	if r.Location == "" {
		return errParamIsRequired("location", "string")
	}

	if r.Link == "" {
		return errParamIsRequired("link", "string")
	}

	if r.Remote == nil {
		return errParamIsRequired("remote", "bool")
	}

	if r.Salary <= 0 {
		return errParamIsRequired("salary", "int64")
	}

	return nil
}

// UpdateOportunity
type UpdateOpportunityRequest struct {
	Role     string `json:"role" example:"Senior Go Developer"`
	Company  string `json:"company" example:"Example Company"`
	Location string `json:"location" example:"Remote"`
	Remote   *bool  `json:"remote" example:"false"`
	Link     string `json:"link" example:"https://example.com/jobs/go"`
	Salary   int64  `json:"salary" example:"9000"`
}

func (r *UpdateOpportunityRequest) Validate() error {
	// If any field is provided, valitation is truthy
	if r.Role != "" || r.Company != "" || r.Location != "" || r.Remote != nil || r.Link != "" || r.Salary > 0 {
		return nil
	}

	// if none of the field were provided, return falsy
	return fmt.Errorf("at least one valid field must be provided")
}
