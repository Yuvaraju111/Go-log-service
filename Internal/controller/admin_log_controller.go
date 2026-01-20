package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-log-service/internal/dto"
	"go-log-service/internal/service"
)

/*
AdminLogController handles Admin audit log APIs
Equivalent to Spring Boot @RestController
*/
type AdminLogController struct {
	auditService service.AdminLogService
}

/*
Constructor (Manual Dependency Injection)
*/
func NewAdminLogController(auditService service.AdminLogService) *AdminLogController {
	return &AdminLogController{
		auditService: auditService,
	}
}

/*
POST /admin-log/api/audit-logs/:page
Equivalent to:
@PostMapping("/audit-logs/{page}")
Used for filtered + paginated search
*/
func (c *AdminLogController) PostAuditLogsByFilters(ctx *gin.Context) {

	// Validate page param
	pageStr := ctx.Param("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid page number",
		})
		return
	}

	// Convert to zero-based index (Java-style pagination)
	page = page - 1

	// Bind request body
	var pageDTO dto.PageDto
	if err := ctx.ShouldBindJSON(&pageDTO); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request body",
		})
		return
	}

	// Default per-page value
	perPage := 10
	if pageDTO.PerPage != nil && *pageDTO.PerPage > 0 {
		perPage = *pageDTO.PerPage
	}

	// Call service
	result, err := c.auditService.MatchFilters(pageDTO, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "error fetching logs",
		})
		return
	}

	// Response
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "logs fetched successfully",
		"result": gin.H{
			"data":        result.Data,
			"currentPage": result.CurrentPage,
			"totalCount":  result.TotalCount,
			"totalPages":  result.TotalPages,
		},
	})
}

/*
GET /admin-log/api/audit-logs/:page
Equivalent to:
@GetMapping("/audit-logs/{page}")
Used for simple paginated fetch without filters
*/
func (c *AdminLogController) GetAuditLogsByFilters(ctx *gin.Context) {

	// Validate page param
	pageStr := ctx.Param("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid page number",
		})
		return
	}

	// Zero-based page index
	page = page - 1

	perPage := 10

	// Empty filter DTO (same as Java behavior)
	pageDTO := dto.PageDto{}

	// Call service
	result, err := c.auditService.MatchFilters(pageDTO, page, perPage)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "error fetching logs",
		})
		return
	}

	// Response
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "logs fetched successfully",
		"result": gin.H{
			"data":        result.Data,
			"currentPage": result.CurrentPage,
			"totalCount":  result.TotalCount,
			"totalPages":  result.TotalPages,
		},
	})
}
