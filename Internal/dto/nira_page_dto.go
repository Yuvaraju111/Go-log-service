package dto

/*
Equivalent to Java:
com.dtt.logs.dto.service.NiraPageDTO
*/
type NiraPageDto struct {
	StartDate       *string `json:"startDate"`
	EndDate         *string `json:"endDate"`
	DocumentNumber  *string `json:"documentNumber"`
	PerPage         *int    `json:"perPage"`
}
