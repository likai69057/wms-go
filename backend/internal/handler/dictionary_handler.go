package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// DictionaryHandler handles dictionary management requests
type DictionaryHandler struct {
	dictionaryService *service.DictionaryService
}

// NewDictionaryHandler creates a new DictionaryHandler
func NewDictionaryHandler() *DictionaryHandler {
	return &DictionaryHandler{
		dictionaryService: service.NewDictionaryService(),
	}
}

// ========== Dictionary Type Handlers ==========

// ListTypes handles dictionary type list request
// @Summary List dictionary types
// @Description Get paginated list of dictionary types with filters
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param code query string false "Type code filter (fuzzy)"
// @Param name query string false "Type name filter (fuzzy)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/dictionaries/types [get]
func (h *DictionaryHandler) ListTypes(c *gin.Context) {
	var req service.TypeListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	types, total, err := h.dictionaryService.ListTypes(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取字典类型列表失败")
		return
	}

	response.SuccessWithPage(c, types, total, req.Page, req.PageSize)
}

// CreateType handles dictionary type creation request
// @Summary Create dictionary type
// @Description Create a new dictionary type
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param request body service.CreateTypeRequest true "Type creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/dictionaries/types [post]
func (h *DictionaryHandler) CreateType(c *gin.Context) {
	var req service.CreateTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的字典类型信息")
		return
	}

	dictType, err := h.dictionaryService.CreateType(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrDictTypeCodeExists) {
			response.Conflict(c, bizerrors.ErrDictTypeCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidTypeCode) {
			response.BadRequest(c, bizerrors.ErrInvalidTypeCode, err.Error())
			return
		}
		response.InternalError(c, "创建字典类型失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   dictType.ID,
		"code": dictType.Code,
	})
}

// UpdateType handles dictionary type update request
// @Summary Update dictionary type
// @Description Update dictionary type information
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param id path int true "Type ID"
// @Param request body service.UpdateTypeRequest true "Type update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/dictionaries/types/{id} [put]
func (h *DictionaryHandler) UpdateType(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的字典类型ID")
		return
	}

	var req service.UpdateTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的字典类型信息")
		return
	}

	if err := h.dictionaryService.UpdateType(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrDictTypeCodeExists) {
			response.Conflict(c, bizerrors.ErrDictTypeCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidTypeCode) {
			response.BadRequest(c, bizerrors.ErrInvalidTypeCode, err.Error())
			return
		}
		response.InternalError(c, "更新字典类型失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteType handles dictionary type deletion request
// @Summary Delete dictionary type
// @Description Delete a dictionary type (only if no items exist)
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param id path int true "Type ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/dictionaries/types/{id} [delete]
func (h *DictionaryHandler) DeleteType(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的字典类型ID")
		return
	}

	if err := h.dictionaryService.DeleteType(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrDictTypeHasItems) {
			response.Conflict(c, bizerrors.ErrDictTypeHasItems, err.Error())
			return
		}
		response.InternalError(c, "删除字典类型失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// ========== Dictionary Item Handlers ==========

// ListItems handles dictionary item list request
// @Summary List dictionary items
// @Description Get all dictionary items for a specific type
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param typeCode query string true "Dictionary type code"
// @Success 200 {object} response.Response{data=[]service.ItemListResponse}
// @Failure 400 {object} response.Response
// @Router /api/dictionaries/items [get]
func (h *DictionaryHandler) ListItems(c *gin.Context) {
	typeCode := c.Query("typeCode")
	if typeCode == "" {
		response.BadRequest(c, 400, "请指定字典类型编码")
		return
	}

	items, err := h.dictionaryService.ListItems(c.Request.Context(), typeCode)
	if err != nil {
		response.InternalError(c, "获取字典项列表失败")
		return
	}

	response.Success(c, items)
}

// CreateItem handles dictionary item creation request
// @Summary Create dictionary item
// @Description Create a new dictionary item
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param request body service.CreateItemRequest true "Item creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/dictionaries/items [post]
func (h *DictionaryHandler) CreateItem(c *gin.Context) {
	var req service.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的字典项信息")
		return
	}

	item, err := h.dictionaryService.CreateItem(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrDictItemCodeExists) {
			response.Conflict(c, bizerrors.ErrDictItemCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrValidationFailed) {
			response.BadRequest(c, bizerrors.ErrValidationFailed, err.Error())
			return
		}
		response.InternalError(c, "创建字典项失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   item.ID,
		"code": item.Code,
	})
}

// UpdateItem handles dictionary item update request
// @Summary Update dictionary item
// @Description Update dictionary item information
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param id path int true "Item ID"
// @Param request body service.UpdateItemRequest true "Item update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/dictionaries/items/{id} [put]
func (h *DictionaryHandler) UpdateItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的字典项ID")
		return
	}

	var req service.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的字典项信息")
		return
	}

	if err := h.dictionaryService.UpdateItem(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrDictItemNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrDictItemCodeExists) {
			response.Conflict(c, bizerrors.ErrDictItemCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrValidationFailed) {
			response.BadRequest(c, bizerrors.ErrValidationFailed, err.Error())
			return
		}
		response.InternalError(c, "更新字典项失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteItem handles dictionary item deletion request
// @Summary Delete dictionary item
// @Description Delete a dictionary item
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param id path int true "Item ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/dictionaries/items/{id} [delete]
func (h *DictionaryHandler) DeleteItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的字典项ID")
		return
	}

	if err := h.dictionaryService.DeleteItem(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrDictItemNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "删除字典项失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// ========== Options API Handler ==========

// GetOptions handles dictionary options request for dropdowns
// @Summary Get dictionary options
// @Description Get enabled dictionary items for dropdown selection
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param typeCode path string true "Dictionary type code"
// @Success 200 {object} response.Response{data=[]service.OptionResponse}
// @Router /api/dictionaries/options/{typeCode} [get]
func (h *DictionaryHandler) GetOptions(c *gin.Context) {
	typeCode := c.Param("typeCode")
	if typeCode == "" {
		response.BadRequest(c, 400, "请指定字典类型编码")
		return
	}

	options, err := h.dictionaryService.GetOptions(c.Request.Context(), typeCode)
	if err != nil {
		response.InternalError(c, "获取字典选项失败")
		return
	}

	response.Success(c, options)
}

// ToggleItemStatus handles dictionary item status toggle request
// @Summary Toggle dictionary item status
// @Description Toggle dictionary item status between enabled and disabled
// @Tags Dictionaries
// @Accept json
// @Produce json
// @Param id path int true "Item ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/dictionaries/items/{id}/toggle-status [put]
func (h *DictionaryHandler) ToggleItemStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的字典项ID")
		return
	}

	if err := h.dictionaryService.ToggleItemStatus(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrDictItemNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "切换字典项状态失败")
		return
	}

	response.SuccessWithMessage(c, "状态切换成功", nil)
}
