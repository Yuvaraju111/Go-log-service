package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AdminAuditLog struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`

	ModuleName         string         `bson:"moduleName" json:"moduleName"`
	ServiceName        string         `bson:"serviceName" json:"serviceName"`
	ActivityName       string         `bson:"activityName" json:"activityName"`
	UserName           string         `bson:"userName" json:"userName"`

	Timestamp          time.Time      `bson:"timestamp" json:"timestamp"`
	DataTransformation string         `bson:"dataTransformation,omitempty" json:"dataTransformation,omitempty"`

	LogMessageType     LogMessageType `bson:"logMessageType" json:"logMessageType"`
	LogMessage         string         `bson:"logMessage" json:"logMessage"`

	Checksum           string         `bson:"checksum" json:"checksum"`
}
