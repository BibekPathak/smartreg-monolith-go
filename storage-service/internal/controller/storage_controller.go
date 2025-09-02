package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/storage-service/internal/service/storage"
)

type StorageController struct {
	Router             *gin.RouterGroup
	SmartregProperties *config.SmartregProperties
	StorageService     storage.StorageService
}

type StorageControllerDeps struct {
	ApiRouter          *gin.RouterGroup
	SmartregProperties *config.SmartregProperties
	StorageService     storage.StorageService
}

func NewStorageController(deps *StorageControllerDeps) *StorageController {
	router := deps.ApiRouter.Group("storage")

	sc := &StorageController{
		Router:             router,
		SmartregProperties: deps.SmartregProperties,
		StorageService:     deps.StorageService,
	}

	router.GET("/getobject/:objectType/:objectId/*versionId", sc.GetObject)
	router.GET("/getobjectmeta/:objectType/:objectId/*versionId", sc.GetObjectMeta)
	router.GET("/getobjects/:objectType")
	return sc
}

func (sc *StorageController) GetObject(c *gin.Context) {
	objectType := c.Param("objectType")
	objectId := c.Param("objectId")
	var versionId *string
	if v := c.Param("versionId"); v != "" {
		versionId = &v
	} else {
		versionId = nil
	}

	resourceObject, err := sc.StorageService.GetObject(objectType, objectId, versionId)
	if err != nil {
		logger.Log.Errorf("could not get object from storage: %s", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: fmt.Sprintf("could not get object from storage: %s", err.Error()),
		})
		return
	}

	b, err := resourceObject.GetFileBytes()
	if err != nil {
		logger.Log.Errorf("could not read object bytes: %s", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: "could not read object, file may be corrupted",
		})
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", resourceObject.Meta.OriginalFileName))
	c.Data(http.StatusOK, "application/octet-stream", b)
}

func (sc *StorageController) GetObjectMeta(c *gin.Context) {
	objectType := c.Param("objectType")
	objectId := c.Param("objectId")
	var versionId *string
	if v := c.Param("versionId"); v != "" {
		versionId = &v
	} else {
		versionId = nil
	}

	objectMeta, err := sc.StorageService.GetObjectMeta(objectType, objectId, versionId)
	if err != nil {
		logger.Log.Errorf("could not get object meta from storage: %s", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: fmt.Sprintf("could not get object meta from storage: %s", err.Error()),
		})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", objectMeta.OriginalFileName))
	c.JSON(http.StatusOK, objectMeta)
}

func (sc *StorageController) GetObjects(c *gin.Context) {
	objectType := c.Param("objectType")
	f := false
	objectMetas, err := sc.StorageService.GetObjects(objectType, &f)
	if err != nil {
		logger.Log.Errorf("could not get objects from storage: %s", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, &errors.AppError{
			Message: fmt.Sprintf("could not get objects from storage: %s", err.Error()),
		})
		return
	}

	c.JSON(http.StatusOK, objectMetas)
}
