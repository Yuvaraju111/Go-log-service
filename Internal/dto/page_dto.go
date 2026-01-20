package dto

/*
Equivalent to Java:
com.dtt.logs.dto.PageDto
*/
type PageDto struct {
	ModuleName *string `json:"moduleName"`
	UserName   *string `json:"userName"`
	StartDate  *string `json:"startDate"`
	EndDate    *string `json:"endDate"`
	PerPage    *int    `json:"perPage"`
}
