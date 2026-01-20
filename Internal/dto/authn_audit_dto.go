package dto

import "go-log-service/internal/model"

/*
Equivalent to Java:
com.dtt.logs.dto.service.AuditDTO
*/
type AuthnAuditDto struct {
	ServiceName            string                    `json:"serviceName"`
	TransactionType        model.TransactionType     `json:"transactionType"`
	LogMessageType         model.LogMessageType      `json:"logMessageType"`
	SignatureType          *model.SignatureType      `json:"signatureType,omitempty"`

	Identifier             string                    `json:"identifier"`
	CorrelationID          string                    `json:"correlationID"`
	TransactionID          string                    `json:"transactionID"`
	SubTransactionID       *string                   `json:"subTransactionID,omitempty"`

	StartTime              string                    `json:"startTime"`
	EndTime                *string                   `json:"endTime,omitempty"`

	GeoLocation            *string                   `json:"geoLocation,omitempty"`
	CallStack              *string                   `json:"callStack,omitempty"`

	LogMessage             string                    `json:"logMessage"`
	TransactionSubType     *string                   `json:"transactionSubType,omitempty"`

	ServiceProviderName    *string                   `json:"serviceProviderName,omitempty"`
	ServiceProviderAppName *string                   `json:"serviceProviderAppName,omitempty"`

	ESealUsed              *bool                     `json:"eSealUsed,omitempty"`

	Checksum               string                    `json:"checksum"`
}
