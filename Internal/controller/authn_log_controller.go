package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-log-service/internal/dto"
	"go-log-service/internal/service"
)

type AuthnLogController struct {
	auditService service.AuthnLogService
	pageService  service.AuthnLogPageService
}

func NewAuthnLogController(
	auditService service.AuthnLogService,
	pageService service.AuthnLogPageService,
) *AuthnLogController {
	return &AuthnLogController{
		auditService: auditService,
		pageService:  pageService,
	}
}

/*
POST /authn-log/api/audit-logs/:page
Used when filters are required (request body)
*/
func (c *AuthnLogController) PostAuthnLogs(ctx *gin.Context) {

	pageStr := ctx.Param("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid page number",
		})
		return
	}
	page = page - 1

	var pageDTO dto.PageDto
	if err := ctx.ShouldBindJSON(&pageDTO); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
		})
		return
	}

	perPage := 10
	if pageDTO.PerPage != nil && *pageDTO.PerPage > 0 {
		perPage = *pageDTO.PerPage
	}

	result, err := c.pageService.MatchFilters(pageDTO, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "error fetching authn logs",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "authn logs fetched",
		"result": gin.H{
			"data":        result.Data,
			"currentPage": result.CurrentPage,
			"totalCount":  result.TotalCount,
			"totalPages":  result.TotalPages,
		},
	})
}

/*
GET /authn-log/api/audit-logs/:page
Used for simple fetch (NO request body)
*/
func (c *AuthnLogController) GetAuthnLogs(ctx *gin.Context) {

	pageStr := ctx.Param("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid page number",
		})
		return
	}
	page = page - 1

	perPage := 10

	// ✅ IMPORTANT FIX:
	// GET should NOT bind JSON
	pageDTO := dto.PageDto{}

	result, err := c.pageService.MatchFilters(pageDTO, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "error fetching authn logs",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "authn logs fetched",
		"result": gin.H{
			"data":        result.Data,
			"currentPage": result.CurrentPage,
			"totalCount":  result.TotalCount,
			"totalPages":  result.TotalPages,
		},
	})
}

/*
POST /authn-log/api/audit-logs/onboarding/otp
*/
func (c *AuthnLogController) GetLastOtp(ctx *gin.Context) {

	var otpDTO dto.OtpDto
	if err := ctx.ShouldBindJSON(&otpDTO); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false})
		return
	}

	log, found, err := c.auditService.GetLastOtp(otpDTO)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	if !found {
		ctx.Status(http.StatusNoContent)
		return
	}

	ctx.JSON(http.StatusOK, log)
}

/*
POST /authn-log/api/audit-logs/onboarding/log
*/
func (c *AuthnLogController) OnboardingLog(ctx *gin.Context) {

	var otp dto.OtpDto
	if err := ctx.ShouldBindJSON(&otp); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false})
		return
	}

	response, err := c.auditService.GetOnboardingLogs(otp)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
