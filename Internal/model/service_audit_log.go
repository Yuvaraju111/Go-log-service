package model

import "time"

/*
Equivalent to:
com.dtt.logs.Model.ServiceAuditLog
*/

// ===================== SERVICE ENUM =====================

type ServiceName string

const (
	SERVICE_PROVIDER_ONBOARDED     ServiceName = "SERVICE_PROVIDER_ONBOARDED"
	SUBSCRIBER_ONBOARDED           ServiceName = "SUBSCRIBER_ONBOARDED"
	CERTIFICATE_PAIR_ISSUED        ServiceName = "CERTIFICATE_PAIR_ISSUED"
	SUBSCRIBER_AUTHENTICATED       ServiceName = "SUBSCRIBER_AUTHENTICATED"
	SUBSCRIBER_AUTHENTICATION_FAILED ServiceName = "SUBSCRIBER_AUTHENTICATION_FAILED"
	SUBSCRIBER_ACCOUNT_LOCKED      ServiceName = "SUBSCRIBER_ACCOUNT_LOCKED"
	SUBSCRIBER_STATUS_UPDATED      ServiceName = "SUBSCRIBER_STATUS_UPDATED"
	AUTHENTICATION_INITIATED       ServiceName = "AUTHENTICATION_INITIATED"
	SUBSCRIBER_LOGOUT              ServiceName = "SUBSCRIBER_LOGOUT"
	DIGITALLY_SIGNED               ServiceName = "DIGITALLY_SIGNED"
	KEY_PAIR_GENERATED             ServiceName = "KEY_PAIR_GENERATED"
	CSR_CREATED                    ServiceName = "CSR_CREATED"
	CERTIFICATE_GENERATED          ServiceName = "CERTIFICATE_GENERATED"
	CERTIFICATE_REVOKED            ServiceName = "CERTIFICATE_REVOKED"
	CERTIFICATE_EXPIRED            ServiceName = "CERTIFICATE_EXPIRED"
	PKI_AUTHENTICATED              ServiceName = "PKI_AUTHENTICATED"
	SIGNATURE_VERIFIED             ServiceName = "SIGNATURE_VERIFIED"
	DIGITALLY_SIGNING_FAILED       ServiceName = "DIGITALLY_SIGNING_FAILED"
	SUBSCRIBER_REGISTRATION        ServiceName = "SUBSCRIBER_REGISTRATION"
	PIN_VERIFICATION               ServiceName = "PIN_VERIFICATION"
	TOKEN_INTROSPECT               ServiceName = "TOKEN_INTROSPECT"
	REGISTRATION_OTP_SENT          ServiceName = "REGISTRATION_OTP_SENT"
	CHECK_CERT_STATUS              ServiceName = "CHECK_CERT_STATUS"
	SIGN_DATA_HSM                  ServiceName = "SIGN_DATA_HSM"
	NIRA_API                       ServiceName = "NIRA_API"
	WALLET                         ServiceName = "WALLET"
	SAVE_DOCUMENT                  ServiceName = "SAVE_DOCUMENT"
	SAVE_DOCUMENT_TO_EDMS          ServiceName = "SAVE_DOCUMENT_TO_EDMS"
	SEND_DOCUMENT_FOR_SIGNING      ServiceName = "SEND_DOCUMENT_FOR_SIGNING"
	RECIEVE_SIGNED_DOCUMENT        ServiceName = "RECIEVE_SIGNED_DOCUMENT"
	VERIFY_SIGNED_DOCUMENT         ServiceName = "VERIFY_SIGNED_DOCUMENT"
	USER_SUBSCRIBTION_FEE          ServiceName = "USER_SUBSCRIBTION_FEE"
	SERVICE_CREDITS_FEE_COLLECTION ServiceName = "SERVICE_CREDITS_FEE_COLLECTION"
	OTHER                          ServiceName = "OTHER"
)

// ===================== DOCUMENT =====================

type ServiceAuditLog struct {
	ID string `bson:"_id,omitempty" json:"id,omitempty"`

	ServiceName     ServiceName     `bson:"serviceName" json:"serviceName"`
	TransactionType TransactionType `bson:"transactionType" json:"transactionType"`
	LogMessageType  LogMessageType  `bson:"logMessageType" json:"logMessageType"`
	SignatureType   SignatureType   `bson:"signatureType,omitempty" json:"signatureType,omitempty"`

	Identifier       string `bson:"identifier,omitempty" json:"identifier,omitempty"`
	CorrelationID    string `bson:"correlationID" json:"correlationID"`
	TransactionID    string `bson:"transactionID" json:"transactionID"`
	SubTransactionID string `bson:"subTransactionID,omitempty" json:"subTransactionID,omitempty"`

	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	StartTime string    `bson:"startTime" json:"startTime"`
	EndTime   string    `bson:"endTime,omitempty" json:"endTime,omitempty"`

	GeoLocation string `bson:"geoLocation,omitempty" json:"geoLocation,omitempty"`
	CallStack   string `bson:"callStack,omitempty" json:"callStack,omitempty"`

	LogMessage         string `bson:"logMessage" json:"logMessage"`
	TransactionSubType string `bson:"transactionSubType,omitempty" json:"transactionSubType,omitempty"`

	ServiceProviderName    string `bson:"serviceProviderName,omitempty" json:"serviceProviderName,omitempty"`
	ServiceProviderAppName string `bson:"serviceProviderAppName,omitempty" json:"serviceProviderAppName,omitempty"`

	ESealUsed *bool  `bson:"eSealUsed,omitempty" json:"eSealUsed,omitempty"`
	Checksum  string `bson:"checksum" json:"checksum"`
}
