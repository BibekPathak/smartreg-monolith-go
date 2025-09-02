package storage

import "time"

type StorageObjectMeta struct {
	ObjectType       string
	ObjectId         string
	VersionId        string
	UploadedBy       string
	IsLatest         bool
	UploadedAt       time.Time
	IsDeleted        bool
	OriginalFileName string
	DeletedBy        string
	ServiceName      string
	Comments         string
	Tags             string
	Version          int
}
