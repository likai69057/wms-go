package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	ctxpkg "wms/internal/pkg/context"
	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// UserHandler handles user management requests
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// List handles user list request
// @Summary List users
// @Description Get paginated list of users
// @Tags Users
// @Accept json
// @Produce json
// @Param username query string false "Username filter"
// @Param name query string false "Name filter"
// @Param status query int false "Status filter (0: disabled, 1: enabled)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/users [get]
func (h *UserHandler) List(c *gin.Context) {
	var req service.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	users, total, err := h.userService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取用户列表失败")
		return
	}

	response.SuccessWithPage(c, users, total, req.Page, req.PageSize)
}

// Create handles user creation request
// @Summary Create user
// @Description Create a new user
// @Tags Users
// @Accept json
// @Produce json
// @Param request body service.CreateUserRequest true "User creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req service.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的用户信息")
		return
	}

	user, err := h.userService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrUsernameExists) {
			response.Conflict(c, bizerrors.ErrInvalidCredentials, err.Error())
			return
		}
		response.InternalError(c, "创建用户失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":       user.ID,
		"username": user.Username,
	})
}

// Get handles get user by ID request
// @Summary Get user
// @Description Get user details by ID
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response{data=service.UserDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/users/{id} [get]
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取用户信息失败")
		return
	}

	response.Success(c, user)
}

// Update handles user update request
// @Summary Update user
// @Description Update user information
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body service.UpdateUserRequest true "User update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的用户信息")
		return
	}

	if err := h.userService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "更新用户失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles user deletion request
// @Summary Delete user
// @Description Delete a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	currentUserID := ctxpkg.GetUserID(c.Request.Context())

	if err := h.userService.Delete(c.Request.Context(), id, currentUserID); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCannotDeleteSelf) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "删除用户失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// UpdateStatus handles user status update request
// @Summary Update user status
// @Description Enable or disable a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body service.UpdateStatusRequest true "Status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/users/{id}/status [put]
func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	var req service.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "无效的状态值")
		return
	}

	currentUserID := ctxpkg.GetUserID(c.Request.Context())

	if err := h.userService.UpdateStatus(c.Request.Context(), id, req.Status, currentUserID); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCannotDisableSelf) {
			response.BadRequest(c, 400, err.Error())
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

// ResetPassword handles password reset request
// @Summary Reset user password
// @Description Reset a user's password (admin operation)
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body service.ResetPasswordRequest true "Password reset request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/users/{id}/password [put]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	var req service.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请输入新密码（至少6位）")
		return
	}

	if err := h.userService.ResetPassword(c.Request.Context(), id, req.NewPassword); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "重置密码失败")
		return
	}

	response.SuccessWithMessage(c, "密码重置成功", nil)
}
