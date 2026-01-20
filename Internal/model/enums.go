package model

// ===================== COMMON ENUMS =====================

type LogMessageType string

const (
	ERROR   LogMessageType = "ERROR"
	INFO    LogMessageType = "INFO"
	WARNING LogMessageType = "WARNING"
	SUCCESS LogMessageType = "SUCCESS"
	FAILURE LogMessageType = "FAILURE"
)

type TransactionType string

const (
	BUSINESS        TransactionType = "BUSINESS"
	SYSTEM_ACTIVITY TransactionType = "SYSTEM_ACTIVITY"
)

type SignatureType string

const (
	XADES SignatureType = "XADES"
	PADES SignatureType = "PADES"
	CADES SignatureType = "CADES"
	DATA  SignatureType = "DATA"
	NONE  SignatureType = "NONE"
)
