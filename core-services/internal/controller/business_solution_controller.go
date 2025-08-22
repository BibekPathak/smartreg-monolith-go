package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/smarbltech/smartreg-monolith-go/core-services/internal/services/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/api"
	buss_soln_api "github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/api/response"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
)

type BusinessSolutionController struct {
	Router             *gin.RouterGroup
	Service            business_solution.BusinessSolutionService
	SmartRegProperties *config.SmartregProperties
}

type BusinessSolutionControllerDeps struct {
	ApiRouter          *gin.RouterGroup
	Service            business_solution.BusinessSolutionService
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

type GetBusinessSolutionResponse response.GenericResponsePage[buss_soln_api.BussSoln]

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

	page, err := strconv.ParseUint(c.DefaultQuery("page", "1"), 10, 64)
	if err != nil || page == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: "Invalid page number",
		})
		return
	}

	size, err := strconv.ParseUint(c.DefaultQuery("size", "10"), 10, 64)
	if err != nil || size == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: "Invalid page size",
		})
		return
	}

	pageable := &api.Pageable{
		Page: uint(page),
		Size: uint(size),
	}

	// Handler logic to get business solutions
	var appErr *errors.AppError
	totalRecords, appErr := cu.Service.GetBusinessSolutionCount(c.Request.Context())
	if appErr != nil {
		statusCode, _ := strconv.Atoi(appErr.ErrorCode)
		c.AbortWithStatusJSON(statusCode, appErr)
		return
	}

	var resp response.GenericResponsePage[buss_soln_api.BussSoln]
	if totalRecords == 0 {
		resp = response.GenericResponsePage[buss_soln_api.BussSoln]{
			Status:     "success",
			Message:    "No business solutions found",
			Data:       nil,
			Total:      0,
			TotalPages: 0,
		}
		c.JSON(http.StatusOK, resp)
		return
	} else {
		var totalPages uint = uint(totalRecords) / uint(size)
		solutions, appErr := cu.Service.GetBusinessSolutionsPaged(c.Request.Context(), pageable)
		if appErr != nil {
			statusCode, _ := strconv.Atoi(appErr.ErrorCode)
			c.AbortWithStatusJSON(statusCode, appErr)
			return
		}

		resp = response.GenericResponsePage[buss_soln_api.BussSoln]{
			Status:     "success",
			Message:    "Business solutions fetched successfully",
			Data:       solutions,
			Total:      uint(len(solutions)),
			TotalPages: totalPages, // Assuming no pagination for simplicity
			PageNum:    uint(pageable.Page),
		}
		c.JSON(http.StatusOK, resp)
	}
}
