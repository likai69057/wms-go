package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// LocationHandler handles location management requests
type LocationHandler struct {
	locationService *service.LocationService
}

// NewLocationHandler creates a new LocationHandler
func NewLocationHandler() *LocationHandler {
	return &LocationHandler{
		locationService: service.NewLocationService(),
	}
}

// List handles location list request
// @Summary List locations
// @Description Get paginated list of locations with filters
// @Tags Locations
// @Accept json
// @Produce json
// @Param warehouseId query int false "Warehouse ID filter"
// @Param code query string false "Location code filter (fuzzy)"
// @Param zone query string false "Zone filter"
// @Param status query int false "Status filter (0: disabled, 1: enabled)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/locations [get]
func (h *LocationHandler) List(c *gin.Context) {
	var req service.LocationListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	locations, total, err := h.locationService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取库位列表失败")
		return
	}

	response.SuccessWithPage(c, locations, total, req.Page, req.PageSize)
}

// Create handles location creation request
// @Summary Create location
// @Description Create a new location with auto-generated code
// @Tags Locations
// @Accept json
// @Produce json
// @Param request body service.CreateLocationRequest true "Location creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/locations [post]
func (h *LocationHandler) Create(c *gin.Context) {
	var req service.CreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的库位信息")
		return
	}

	location, err := h.locationService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrLocationCodeExists) {
			response.Conflict(c, bizerrors.ErrLocationCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrWarehouseNotFoundForLocation) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "创建库位失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      location.ID,
		"code":    location.Code,
		"barcode": location.Barcode,
	})
}

// Get handles get location by ID request
// @Summary Get location
// @Description Get location details by ID
// @Tags Locations
// @Accept json
// @Produce json
// @Param id path int true "Location ID"
// @Success 200 {object} response.Response{data=service.LocationDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/locations/{id} [get]
func (h *LocationHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的库位ID")
		return
	}

	location, err := h.locationService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取库位信息失败")
		return
	}

	response.Success(c, location)
}

// Update handles location update request
// @Summary Update location
// @Description Update location information
// @Tags Locations
// @Accept json
// @Produce json
// @Param id path int true "Location ID"
// @Param request body service.UpdateLocationRequest true "Location update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/locations/{id} [put]
func (h *LocationHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的库位ID")
		return
	}

	var req service.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的库位信息")
		return
	}

	if err := h.locationService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrLocationCodeExists) {
			response.Conflict(c, bizerrors.ErrLocationCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrWarehouseNotFoundForLocation) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "更新库位失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles location deletion request
// @Summary Delete location
// @Description Delete a location (only if no stock exists)
// @Tags Locations
// @Accept json
// @Produce json
// @Param id path int true "Location ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/locations/{id} [delete]
func (h *LocationHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的库位ID")
		return
	}

	if err := h.locationService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrLocationHasStock) {
			response.Conflict(c, bizerrors.ErrLocationHasStock, err.Error())
			return
		}
		response.InternalError(c, "删除库位失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// UpdateStatus handles location status update request
// @Summary Update location status
// @Description Enable or disable a location
// @Tags Locations
// @Accept json
// @Produce json
// @Param id path int true "Location ID"
// @Param request body service.UpdateLocationStatusRequest true "Status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/locations/{id}/status [put]
func (h *LocationHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的库位ID")
		return
	}

	var req service.UpdateLocationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "无效的状态值")
		return
	}

	if err := h.locationService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "更新状态失败")
		return
	}

	message := "启用成功"
	if req.Status == 0 {
		message = "禁用成功"
	}
	response.SuccessWithMessage(c, message, nil)
}

// GetOptions handles get locations for dropdown request
// @Summary Get location options
// @Description Get all enabled locations for a warehouse (for dropdown lists)
// @Tags Locations
// @Accept json
// @Produce json
// @Param warehouseId query int true "Warehouse ID"
// @Success 200 {object} response.Response{data=[]service.LocationOption}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/locations/options [get]
func (h *LocationHandler) GetOptions(c *gin.Context) {
	warehouseIDStr := c.Query("warehouseId")
	if warehouseIDStr == "" {
		response.BadRequest(c, 400, "请选择仓库")
		return
	}

	warehouseID, err := strconv.ParseUint(warehouseIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	options, err := h.locationService.GetOptionsByWarehouse(c.Request.Context(), warehouseID)
	if err != nil {
		response.InternalError(c, "获取库位选项失败")
		return
	}

	response.Success(c, options)
}

// GetZones handles get zones for a warehouse request
// @Summary Get zones
// @Description Get all distinct zones for a warehouse
// @Tags Locations
// @Accept json
// @Produce json
// @Param warehouseId query int true "Warehouse ID"
// @Success 200 {object} response.Response{data=[]string}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/locations/zones [get]
func (h *LocationHandler) GetZones(c *gin.Context) {
	warehouseIDStr := c.Query("warehouseId")
	if warehouseIDStr == "" {
		response.BadRequest(c, 400, "请选择仓库")
		return
	}

	warehouseID, err := strconv.ParseUint(warehouseIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	zones, err := h.locationService.GetZonesByWarehouse(c.Request.Context(), warehouseID)
	if err != nil {
		response.InternalError(c, "获取区域列表失败")
		return
	}

	response.Success(c, zones)
}

// BatchCreate handles batch location creation request
// @Summary Batch create locations
// @Description Create multiple locations at once
// @Tags Locations
// @Accept json
// @Produce json
// @Param request body service.BatchCreateLocationRequest true "Batch creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/locations/batch [post]
func (h *LocationHandler) BatchCreate(c *gin.Context) {
	var req service.BatchCreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的批量创建信息")
		return
	}

	count, err := h.locationService.BatchCreate(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrWarehouseNotFoundForLocation) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "批量创建库位失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "批量创建成功", gin.H{
		"count": count,
	})
}

// GetBarcodesRequest represents the request for getting barcodes
type GetBarcodesRequest struct {
	IDs []uint64 `json:"ids" binding:"required,min=1"`
}

// GetBarcodes handles get barcodes for printing request
// @Summary Get location barcodes
// @Description Get barcode data for specified locations (for printing)
// @Tags Locations
// @Accept json
// @Produce json
// @Param request body GetBarcodesRequest true "Location IDs"
// @Success 200 {object} response.Response{data=[]service.LocationBarcodeResponse}
// @Failure 400 {object} response.Response
// @Router /api/locations/barcodes [post]
func (h *LocationHandler) GetBarcodes(c *gin.Context) {
	var req GetBarcodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请选择要打印的库位")
		return
	}

	barcodes, err := h.locationService.GetBarcodes(c.Request.Context(), req.IDs)
	if err != nil {
		response.InternalError(c, "获取条码数据失败")
		return
	}

	response.Success(c, barcodes)
}

// GetByBarcode handles get location by barcode request
// @Summary Get location by barcode
// @Description Get location details by scanning barcode
// @Tags Locations
// @Accept json
// @Produce json
// @Param barcode query string true "Location barcode"
// @Success 200 {object} response.Response{data=service.LocationDetailResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/locations/barcode [get]
func (h *LocationHandler) GetByBarcode(c *gin.Context) {
	barcode := c.Query("barcode")
	if barcode == "" {
		response.BadRequest(c, 400, "请提供条码")
		return
	}

	location, err := h.locationService.GetByBarcode(c.Request.Context(), barcode)
	if err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, "库位不存在或条码无效")
			return
		}
		response.InternalError(c, "获取库位信息失败")
		return
	}

	response.Success(c, location)
}
