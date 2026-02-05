package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// CustomerHandler handles customer management requests
type CustomerHandler struct {
	customerService *service.CustomerService
}

// NewCustomerHandler creates a new CustomerHandler
func NewCustomerHandler() *CustomerHandler {
	return &CustomerHandler{
		customerService: service.NewCustomerService(),
	}
}

// List handles customer list request
// @Summary List customers
// @Description Get paginated list of customers with fuzzy search
// @Tags Customers
// @Accept json
// @Produce json
// @Param code query string false "Customer code filter (fuzzy)"
// @Param name query string false "Customer name filter (fuzzy)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/customers [get]
func (h *CustomerHandler) List(c *gin.Context) {
	var req service.CustomerListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	customers, total, err := h.customerService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取客户列表失败")
		return
	}

	response.SuccessWithPage(c, customers, total, req.Page, req.PageSize)
}

// Create handles customer creation request
// @Summary Create customer
// @Description Create a new customer
// @Tags Customers
// @Accept json
// @Produce json
// @Param request body service.CreateCustomerRequest true "Customer creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/customers [post]
func (h *CustomerHandler) Create(c *gin.Context) {
	var req service.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的客户信息")
		return
	}

	customer, err := h.customerService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrCustomerCodeExists) {
			response.Conflict(c, bizerrors.ErrCustomerCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建客户失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   customer.ID,
		"code": customer.Code,
	})
}

// Get handles get customer by ID request
// @Summary Get customer
// @Description Get customer details by ID
// @Tags Customers
// @Accept json
// @Produce json
// @Param id path int true "Customer ID"
// @Success 200 {object} response.Response{data=service.CustomerDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/customers/{id} [get]
func (h *CustomerHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的客户ID")
		return
	}

	customer, err := h.customerService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrCustomerNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取客户信息失败")
		return
	}

	response.Success(c, customer)
}

// Update handles customer update request
// @Summary Update customer
// @Description Update customer information
// @Tags Customers
// @Accept json
// @Produce json
// @Param id path int true "Customer ID"
// @Param request body service.UpdateCustomerRequest true "Customer update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/customers/{id} [put]
func (h *CustomerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的客户ID")
		return
	}

	var req service.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的客户信息")
		return
	}

	if err := h.customerService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrCustomerNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCustomerCodeExists) {
			response.Conflict(c, bizerrors.ErrCustomerCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新客户失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles customer deletion request
// @Summary Delete customer
// @Description Delete a customer (only if no sales orders exist)
// @Tags Customers
// @Accept json
// @Produce json
// @Param id path int true "Customer ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/customers/{id} [delete]
func (h *CustomerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的客户ID")
		return
	}

	if err := h.customerService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrCustomerNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCustomerHasOrders) {
			response.Conflict(c, bizerrors.ErrCustomerHasOrders, err.Error())
			return
		}
		response.InternalError(c, "删除客户失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
