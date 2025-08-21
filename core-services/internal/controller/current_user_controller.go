package controller

import "github.com/gin-gonic/gin"

type CurrentUserController struct {
	Router *gin.RouterGroup
}

type CurrentUserControllerDeps struct {
	ApiRouter *gin.RouterGroup
}

func NewCurrentUserController(deps *CurrentUserControllerDeps) *CurrentUserController {
	router := deps.ApiRouter.Group("user")
	cu := &CurrentUserController{
		Router: router,
	}

	router.POST("/auth", cu.Login)

	return cu
}

func (cu *CurrentUserController) Login(c *gin.Context) {

}
