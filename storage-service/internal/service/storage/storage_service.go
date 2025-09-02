package storage

import (
	"fmt"

	"github.com/smarbltech/smartreg-monolith-go/core/api/models/storage"
)

type StorageService interface {
	CreateObjectName(objectType, objectId string) string
	GetObject(objectType, objectId string, versionId *string) (*storage.ResourceObject, error)
	GetObjectMeta(objectType, objectId string, versionId *string) (*storage.StorageObjectMeta, error)
	GetObjects(objectType string, includeVersions *bool) ([]*storage.StorageObjectMeta, error)
	GetObjectVersions(objectType, objectId string) ([]*storage.StorageObjectMeta, error)
	SaveObject(serviceName, objectId, objectType string, resourceObject *storage.ResourceObject, resourceRequest *storage.ResourceRequest) (*storage.StorageObjectMeta, error)
	RemoveObject(serviceName, objectType, objectId, versionId string) error
}

// Implement the default methods on this and embed this struct into the implementations
type DefaultStorageService struct {
}

func (s *DefaultStorageService) CreateObjectName(objectType, objectId string) string {
	return fmt.Sprintf("%s/%s", objectType, objectId)
}
