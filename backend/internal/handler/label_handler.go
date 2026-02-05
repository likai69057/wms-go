package handler

import (
	"strconv"

	"wms/internal/pkg/response"
	"wms/internal/service"

	"github.com/gin-gonic/gin"
)

type LabelHandler struct {
	labelService *service.LabelService
}

func NewLabelHandler() *LabelHandler {
	return &LabelHandler{
		labelService: service.NewLabelService(),
	}
}

// QuickPrintLabel 快速打印标签
// @Summary 快速打印标签
// @Tags Label
// @Accept json
// @Produce json
// @Param request body service.QuickPrintLabelRequest true "打印请求"
// @Success 200 {object} response.Response{data=service.QuickPrintLabelResponse}
// @Router /api/labels/quick-print [post]
func (h *LabelHandler) QuickPrintLabel(c *gin.Context) {
	var req service.QuickPrintLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := h.labelService.QuickPrintLabel(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// ListTemplates 获取标签模板列表
// @Summary 获取标签模板列表
// @Tags Label
// @Produce json
// @Success 200 {object} response.Response{data=[]model.LabelTemplate}
// @Router /api/labels/templates [get]
func (h *LabelHandler) ListTemplates(c *gin.Context) {
	templates, err := h.labelService.ListTemplates(c.Request.Context())
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, templates)
}

// GetTemplate 获取标签模板详情
// @Summary 获取标签模板详情
// @Tags Label
// @Produce json
// @Param id path int true "模板ID"
// @Success 200 {object} response.Response{data=model.LabelTemplate}
// @Router /api/labels/templates/{id} [get]
func (h *LabelHandler) GetTemplate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的模板ID")
		return
	}

	template, err := h.labelService.GetTemplateByID(c.Request.Context(), id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, template)
}

// CreateTemplate 创建标签模板
// @Summary 创建标签模板
// @Tags Label
// @Accept json
// @Produce json
// @Param request body service.CreateTemplateRequest true "模板信息"
// @Success 200 {object} response.Response{data=model.LabelTemplate}
// @Router /api/labels/templates [post]
func (h *LabelHandler) CreateTemplate(c *gin.Context) {
	var req service.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	template, err := h.labelService.CreateTemplate(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, template)
}

// UpdateTemplate 更新标签模板
// @Summary 更新标签模板
// @Tags Label
// @Accept json
// @Produce json
// @Param id path int true "模板ID"
// @Param request body service.UpdateTemplateRequest true "模板信息"
// @Success 200 {object} response.Response
// @Router /api/labels/templates/{id} [put]
func (h *LabelHandler) UpdateTemplate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的模板ID")
		return
	}

	var req service.UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := h.labelService.UpdateTemplate(c.Request.Context(), id, &req); err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteTemplate 删除标签模板
// @Summary 删除标签模板
// @Tags Label
// @Produce json
// @Param id path int true "模板ID"
// @Success 200 {object} response.Response
// @Router /api/labels/templates/{id} [delete]
func (h *LabelHandler) DeleteTemplate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的模板ID")
		return
	}

	if err := h.labelService.DeleteTemplate(c.Request.Context(), id); err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// PreAllocateLabel 预分配标签打印
// @Summary 预分配标签打印（关联销售订单）
// @Description 打印预分配标签，生成的箱码将关联销售订单，支持直发出库
// @Tags Label
// @Accept json
// @Produce json
// @Param request body service.PreAllocateLabelRequest true "预分配打印请求"
// @Success 200 {object} response.Response{data=service.PreAllocateLabelResponse}
// @Router /api/labels/pre-allocate [post]
func (h *LabelHandler) PreAllocateLabel(c *gin.Context) {
	var req service.PreAllocateLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := h.labelService.PreAllocateLabel(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// CreateBatchInboundSession 创建批量入库会话
// @Summary 创建批量入库会话（用于生成批量入库二维码）
// @Description 根据预分配箱码列表创建批量入库会话，返回会话信息用于生成二维码
// @Tags Label
// @Accept json
// @Produce json
// @Param request body service.CreateBatchInboundSessionRequest true "箱码列表"
// @Success 200 {object} response.Response{data=service.BatchInboundSession}
// @Router /api/labels/batch-inbound-session [post]
func (h *LabelHandler) CreateBatchInboundSession(c *gin.Context) {
	var req service.CreateBatchInboundSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := h.labelService.CreateBatchInboundSession(c.Request.Context(), req.BoxCodes)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// ProcessBatchInbound 处理批量入库
// @Summary 处理批量入库（PDA扫描批量入库二维码后调用）
// @Description 将指定箱码批量入库到指定库位
// @Tags Label
// @Accept json
// @Produce json
// @Param request body service.ProcessBatchInboundRequest true "批量入库请求"
// @Success 200 {object} response.Response{data=service.ProcessBatchInboundResponse}
// @Router /api/labels/batch-inbound [post]
func (h *LabelHandler) ProcessBatchInbound(c *gin.Context) {
	var req service.ProcessBatchInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result, err := h.labelService.ProcessBatchInbound(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, result)
}
