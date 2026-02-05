package handler

import (
	"github.com/gin-gonic/gin"

	pkgctx "wms/internal/pkg/context"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// ScanSessionHandler handles scan session requests
type ScanSessionHandler struct {
	sessionService *service.ScanSessionService
}

// NewScanSessionHandler creates a new ScanSessionHandler
func NewScanSessionHandler() *ScanSessionHandler {
	return &ScanSessionHandler{
		sessionService: service.NewScanSessionService(),
	}
}

// Create creates a new scan session
// @Summary Create scan session
// @Tags ScanSession
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions [post]
func (h *ScanSessionHandler) Create(c *gin.Context) {
	userID := pkgctx.GetUserID(c)

	session, err := h.sessionService.CreateSession(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "创建会话失败: "+err.Error())
		return
	}

	response.Success(c, session)
}

// Get returns session info
// @Summary Get scan session
// @Tags ScanSession
// @Accept json
// @Produce json
// @Param id path string true "Session ID"
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions/{id} [get]
func (h *ScanSessionHandler) Get(c *gin.Context) {
	sessionID := c.Param("id")

	session, err := h.sessionService.GetSession(c.Request.Context(), sessionID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, session)
}

// Close closes a scan session
// @Summary Close scan session
// @Tags ScanSession
// @Accept json
// @Produce json
// @Param id path string true "Session ID"
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions/{id} [delete]
func (h *ScanSessionHandler) Close(c *gin.Context) {
	sessionID := c.Param("id")

	if err := h.sessionService.CloseSession(c.Request.Context(), sessionID); err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, nil)
}

// ScanBoxRequest represents the request for scanning a box
type ScanBoxRequest struct {
	BoxCode string `json:"boxCode" binding:"required"`
}

// Scan scans a box code
// @Summary Scan box code
// @Tags ScanSession
// @Accept json
// @Produce json
// @Param id path string true "Session ID"
// @Param request body ScanBoxRequest true "Scan request"
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions/{id}/scan [post]
func (h *ScanSessionHandler) Scan(c *gin.Context) {
	sessionID := c.Param("id")

	var req ScanBoxRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := h.sessionService.ScanBox(c.Request.Context(), sessionID, req.BoxCode)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

// RemoveBox removes a scanned box from the session
// @Summary Remove scanned box
// @Tags ScanSession
// @Accept json
// @Produce json
// @Param id path string true "Session ID"
// @Param code path string true "Box code"
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions/{id}/boxes/{code} [delete]
func (h *ScanSessionHandler) RemoveBox(c *gin.Context) {
	sessionID := c.Param("id")
	boxCode := c.Param("code")

	if err := h.sessionService.RemoveBox(c.Request.Context(), sessionID, boxCode); err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, nil)
}

// Generate generates outbound orders from scanned boxes
// @Summary Generate outbound orders
// @Tags ScanSession
// @Accept json
// @Produce json
// @Param id path string true "Session ID"
// @Success 200 {object} response.Response
// @Router /api/v1/pda/scan-sessions/{id}/generate [post]
func (h *ScanSessionHandler) Generate(c *gin.Context) {
	sessionID := c.Param("id")
	userID := pkgctx.GetUserID(c)

	result, err := h.sessionService.GenerateOrders(c.Request.Context(), sessionID, userID)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}
