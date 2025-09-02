package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/storage"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
)

type MinioStorageService struct {
	DefaultStorageService
	client        *minio.Client
	storageBucket string
}

func NewStorageService(smartregProperties *config.SmartregProperties) (StorageService, error) {
	logger.Log.Infof("Storage Adapter - %s", smartregProperties.Storage.Adapter)

	endpoint := smartregProperties.Storage.Minio.ServiceUrl
	secretKey := smartregProperties.Storage.Minio.SecretKey
	accessKey := smartregProperties.Storage.Minio.AccessKey
	storageBucketName := smartregProperties.Storage.Minio.StorageBucketName

	endpointURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("error parsing minio url: %w", err)
	}
	minioClient, err := minio.New(endpointURL.Host, &minio.Options{
		Creds: credentials.NewStaticV4(secretKey, accessKey, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("error creating minio client: %w", err)
	}

	exists, err := minioClient.BucketExists(context.Background(), storageBucketName)
	if err != nil {
		return nil, fmt.Errorf("error checking if storage bucket exists: %w", err)
	}

	if !exists {
		err := minioClient.MakeBucket(context.Background(), storageBucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("error making storage bucket: %w", err)
		}
	}

	return &MinioStorageService{
		client:        minioClient,
		storageBucket: storageBucketName,
	}, nil
}

func (m *MinioStorageService) GetObject(objectType string, objectId string, versionId *string) (*storage.ResourceObject, error) {
	opts := minio.GetObjectOptions{}
	if versionId != nil && *versionId != "/" {
		opts.VersionID = *versionId
	}
	obj, err := m.client.GetObject(context.Background(), m.storageBucket, m.CreateObjectName(objectType, objectId), opts)
	if err != nil {
		return nil, fmt.Errorf("error getting object from storage: %w", err)
	}

	meta, err := m.GetObjectMeta(objectType, objectId, &opts.VersionID)
	if err != nil {
		return nil, err
	}
	return &storage.ResourceObject{
		FileName: objectId,
		Reader:   obj,
		Meta:     *meta,
	}, nil
}

func (m *MinioStorageService) RemoveObject(serviceName string, objectType string, objectId string, versionId string) error {
	panic("unimplemented")
}

func (m *MinioStorageService) SaveObject(serviceName string, objectId string, objectType string, resourceObject *storage.ResourceObject, resourceRequest *storage.ResourceRequest) (*storage.StorageObjectMeta, error) {
	panic("unimplemented")
}

func (m *MinioStorageService) GetObjectMeta(objectType string, objectId string, versionId *string) (*storage.StorageObjectMeta, error) {
	opts := &minio.StatObjectOptions{}
	if versionId != nil {
		opts.VersionID = *versionId
	}

	stat, err := m.client.StatObject(context.Background(), m.storageBucket, m.CreateObjectName(objectType, objectId), *opts)
	if err != nil {
		return nil, fmt.Errorf("error getting stat object: %w", err)
	}

	var meta storage.StorageObjectMeta
	b, _ := json.Marshal(stat.UserMetadata)
	err = json.Unmarshal(b, &meta)
	if err != nil {
		return nil, fmt.Errorf("error converting from minio metadata: %w", err)
	}

	return &meta, nil
}

func (m *MinioStorageService) GetObjectVersions(objectType string, objectId string) ([]*storage.StorageObjectMeta, error) {
	panic("unimplemented")
}

func (m *MinioStorageService) GetObjects(objectType string, includeVersions *bool) ([]*storage.StorageObjectMeta, error) {
	panic("unimplemented")
}
