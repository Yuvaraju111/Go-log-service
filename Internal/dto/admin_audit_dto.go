package dto

import "go-log-service/internal/model"

/*
Equivalent to Java:
com.dtt.logs.dto.AuditDto
*/
type AuditDto struct {
	ModuleName         string                   `json:"moduleName"`
	ServiceName        string                   `json:"serviceName"`
	ActivityName       string                   `json:"activityName"`
	UserName           string                   `json:"userName"`
	DataTransformation string                   `json:"dataTransformation"`
	LogMessageType     model.LogMessageType     `json:"logMessageType"`
	LogMessage         string                   `json:"logMessage"`
	Checksum           string                   `json:"checksum"`
}
