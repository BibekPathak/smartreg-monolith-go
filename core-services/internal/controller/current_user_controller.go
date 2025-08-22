package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/login"
	"github.com/smarbltech/smartreg-monolith-go/core/api/response"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/services/user_service"
)

type CurrentUserController struct {
	Router             *gin.RouterGroup
	UserService        user_service.UserService
	SmartregProperties *config.SmartregProperties
}

type CurrentUserControllerDeps struct {
	ApiRouter          *gin.RouterGroup
	UserService        user_service.UserService
	SmartregProperties *config.SmartregProperties
}

func NewCurrentUserController(deps *CurrentUserControllerDeps) *CurrentUserController {
	router := deps.ApiRouter.Group("user")
	cu := &CurrentUserController{
		Router:             router,
		UserService:        deps.UserService,
		SmartregProperties: deps.SmartregProperties,
	}

	router.POST("/auth", cu.Login)

	return cu
}

// Login godoc
//
//	@Tags			Current User
//
//	@Summary		Login
//	@Description	Login and generate a token
//	@Accepts		json
//	@Produce		json
//	@Param			loginRequest	body		login.LoginRequest		true	"loginRequest object"
//
//	@Success		200				{object}	response.LoginResponse	"Login Success"
//	@Failure		500				{object}	response.ErrorResponse	"Internal Server Error"
//
//	@Router			/api/v1/user/auth [post]
func (cu *CurrentUserController) Login(c *gin.Context) {
	var loginRequest login.LoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		logger.Log.Errorf("invalid request body - %s", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}

	securityType := cu.SmartregProperties.Security.Adapter

	var token string
	var err *errors.AppError
	switch securityType {
	case config.JWT:
		// validate request
		if loginRequest.Email == "" || loginRequest.Password == "" {
			c.AbortWithStatusJSON(http.StatusBadGateway, &errors.AppError{
				Message: "email and password cannot be null",
			})
			return
		}

		token, err = cu.UserService.LoginAndGenerateToken(c.Request.Context(), loginRequest.Email, loginRequest.Password)
		if err != nil {
			statusCode, _ := strconv.Atoi(err.ErrorCode)
			c.AbortWithStatusJSON(statusCode, err)
			return
		}

	case config.OAUTH:

	case config.SAML:
		// TODO: add saml login
	default:
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message:   "invalid login method",
			ErrorCode: errors.ERR_BAD_REQUEST,
		})
		return
	}

	expiryTime, err := cu.UserService.GetExpiryTimeFromToken(c.Request.Context(), token)
	if err != nil {
		logger.Log.Errorf("could not get expiry time from token: %s", err)
	}

	res := response.LoginResponse{
		Token:      token,
		ExpiryTime: fmt.Sprintf("%d", expiryTime),
		Status:     fmt.Sprintf("%d", http.StatusOK),
		Message:    "Authenticated Successfully",
	}

	c.JSON(http.StatusOK, res)
}
