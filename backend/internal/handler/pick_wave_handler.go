package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/context"
	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// PickWaveHandler handles pick wave management requests
type PickWaveHandler struct {
	pickWaveService *service.PickWaveService
}

// NewPickWaveHandler creates a new PickWaveHandler
func NewPickWaveHandler() *PickWaveHandler {
	return &PickWaveHandler{
		pickWaveService: service.NewPickWaveService(),
	}
}

// List handles pick wave list request
// @Summary List pick waves
// @Description Get paginated list of pick waves with filters
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param waveNo query string false "Wave number filter (fuzzy)"
// @Param status query string false "Status filter"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/pick-waves [get]
func (h *PickWaveHandler) List(c *gin.Context) {
	var req service.PickWaveListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	waves, total, err := h.pickWaveService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取波次列表失败")
		return
	}

	response.SuccessWithPage(c, waves, total, req.Page, req.PageSize)
}

// Create handles pick wave creation request
// @Summary Create pick wave
// @Description Create a new pick wave with outbound orders
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param request body service.CreatePickWaveRequest true "Pick wave creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pick-waves [post]
func (h *PickWaveHandler) Create(c *gin.Context) {
	var req service.CreatePickWaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请选择出库单")
		return
	}

	userID := context.GetUserID(c)
	wave, err := h.pickWaveService.Create(c.Request.Context(), &req, userID)
	if err != nil {
		if errors.Is(err, service.ErrPickWaveOrdersRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPickWaveOrderNotPending) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		response.InternalError(c, "创建波次失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":     wave.ID,
		"waveNo": wave.WaveNo,
	})
}

// Get handles get pick wave by ID request
// @Summary Get pick wave
// @Description Get pick wave details by ID with orders
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param id path int true "Pick Wave ID"
// @Success 200 {object} response.Response{data=service.PickWaveDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/pick-waves/{id} [get]
func (h *PickWaveHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的波次ID")
		return
	}

	wave, err := h.pickWaveService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrPickWaveNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取波次信息失败")
		return
	}

	response.Success(c, wave)
}

// Delete handles pick wave deletion request
// @Summary Delete pick wave
// @Description Delete a pick wave (only if pending)
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param id path int true "Pick Wave ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/pick-waves/{id} [delete]
func (h *PickWaveHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的波次ID")
		return
	}

	if err := h.pickWaveService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrPickWaveNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPickWaveCannotDelete) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		response.InternalError(c, "删除波次失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetPendingWaves handles get pending pick waves for PDA
// @Summary Get pending pick waves
// @Description Get pending pick waves for PDA picking
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]service.PickWaveListResponse}
// @Router /api/pick-waves/pending [get]
func (h *PickWaveHandler) GetPendingWaves(c *gin.Context) {
	waves, err := h.pickWaveService.GetPendingWaves(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取待拣货波次失败")
		return
	}

	response.Success(c, waves)
}

// GetPickTasks handles get wave pick tasks request (Task 7.2)
// @Summary Get wave pick tasks
// @Description Get merged pick tasks for a wave
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param id path int true "Pick Wave ID"
// @Success 200 {object} response.Response{data=[]service.WavePickTaskResponse}
// @Failure 404 {object} response.Response
// @Router /api/pick-waves/{id}/pick-tasks [get]
func (h *PickWaveHandler) GetPickTasks(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的波次ID")
		return
	}

	tasks, err := h.pickWaveService.GetWavePickTasks(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrPickWaveNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取拣货任务失败: "+err.Error())
		return
	}

	response.Success(c, tasks)
}

// Start handles start wave picking request (Task 7.3)
// @Summary Start wave picking
// @Description Start picking for a wave
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param id path int true "Pick Wave ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/pick-waves/{id}/start [post]
func (h *PickWaveHandler) Start(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的波次ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.pickWaveService.StartWave(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrPickWaveNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
		return
	}

	response.SuccessWithMessage(c, "开始拣货成功", nil)
}

// Complete handles complete wave picking request (Task 7.3)
// @Summary Complete wave picking
// @Description Complete picking for a wave
// @Tags Pick Waves
// @Accept json
// @Produce json
// @Param id path int true "Pick Wave ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/pick-waves/{id}/complete [post]
func (h *PickWaveHandler) Complete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的波次ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.pickWaveService.CompleteWave(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrPickWaveNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
		return
	}

	response.SuccessWithMessage(c, "波次完成", nil)
}
