package dto

/*
Equivalent to:
com.dtt.logs.dto.service.OtpDTO
*/
type OtpDto struct {
	Identifier string `json:"identifier"`
	Suid       string `json:"suid"`
	Email      string `json:"email"`
}
