package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/smarbltech/smartreg-monolith-go/core-services/internal/services"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/api/response"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
)

type BusinessSolutionController struct {
	Router             *gin.RouterGroup
	Service            *services.BusinessSolutionService
	SmartRegProperties *config.SmartregProperties
}

type BusinessSolutionControllerDeps struct {
	ApiRouter          *gin.RouterGroup
	Service            *services.BusinessSolutionService
	SmartregProperties *config.SmartregProperties
}

func NewBusinessSolutionController(deps *BusinessSolutionControllerDeps) *BusinessSolutionController {
	router := deps.ApiRouter.Group("solution")
	cu := &BusinessSolutionController{
		Router:             router,
		Service:            deps.Service,
		SmartRegProperties: deps.SmartregProperties,
	}

	router.GET("", cu.GetBusinessSolutions)

	return cu
}

type GetBusinessSolutionResponse response.GenericResponsePage[business_solution.BussSoln]

// GetBusinessSolutions godoc
//
//	@Tags			Business Solution
//
//	@Summary		Get Business Solutions
//	@Description	Get All Business Solutions
//	@Produce		json
//	@Success		200	{object}	GetBusinessSolutionResponse	"Get Business Solutions"
//	@Failure		500	{object}	response.ErrorResponse		"Internal Server Error"
//
//	@Router			/api/v1/solution [get]
func (cu *BusinessSolutionController) GetBusinessSolutions(c *gin.Context) {
	// Handler logic to get business solutions

	solutions, err := cu.Service.GetAllBusinessSolutions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch business solutions"})
		return
	}
	var resp response.GenericResponsePage[business_solution.BussSoln]
	if len(solutions) == 0 {
		resp = response.GenericResponsePage[business_solution.BussSoln]{
			Status:  "success",
			Message: "No business solutions found",
			Data:    nil,
			Total:   0,
		}
		c.JSON(http.StatusOK, resp)
		return
	} else {
		resp = response.GenericResponsePage[business_solution.BussSoln]{
			Status:     "success",
			Message:    "Business solutions fetched successfully",
			Data:       solutions,
			Total:      int64(len(solutions)),
			TotalPages: 1, // Assuming no pagination for simplicity
			PageNum:    1,
		}
		c.JSON(http.StatusOK, resp)
	}
}
