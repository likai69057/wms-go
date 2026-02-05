package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/service"
)

// RoleHandler handles role management requests
type RoleHandler struct {
	roleService *service.RoleService
}

// NewRoleHandler creates a new RoleHandler
func NewRoleHandler() *RoleHandler {
	return &RoleHandler{
		roleService: service.NewRoleService(),
	}
}

// List handles role list request
// @Summary List roles
// @Description Get paginated list of roles
// @Tags Roles
// @Accept json
// @Produce json
// @Param name query string false "Role name filter"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/roles [get]
func (h *RoleHandler) List(c *gin.Context) {
	var req service.RoleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	roles, total, err := h.roleService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取角色列表失败")
		return
	}

	response.SuccessWithPage(c, roles, total, req.Page, req.PageSize)
}

// Create handles role creation request
// @Summary Create role
// @Description Create a new role
// @Tags Roles
// @Accept json
// @Produce json
// @Param request body service.CreateRoleRequest true "Role creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/roles [post]
func (h *RoleHandler) Create(c *gin.Context) {
	var req service.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的角色信息")
		return
	}

	role, err := h.roleService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrRoleNameExists) {
			response.Conflict(c, 409, err.Error())
			return
		}
		response.InternalError(c, "创建角色失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   role.ID,
		"name": role.Name,
	})
}

// Get handles get role by ID request
// @Summary Get role
// @Description Get role details by ID
// @Tags Roles
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Success 200 {object} response.Response{data=service.RoleDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/roles/{id} [get]
func (h *RoleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的角色ID")
		return
	}

	role, err := h.roleService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取角色信息失败")
		return
	}

	response.Success(c, role)
}

// Update handles role update request
// @Summary Update role
// @Description Update role information
// @Tags Roles
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Param request body service.UpdateRoleRequest true "Role update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/roles/{id} [put]
func (h *RoleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的角色ID")
		return
	}

	var req service.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的角色信息")
		return
	}

	if err := h.roleService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrRoleNameExists) {
			response.Conflict(c, 409, err.Error())
			return
		}
		response.InternalError(c, "更新角色失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles role deletion request
// @Summary Delete role
// @Description Delete a role
// @Tags Roles
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/roles/{id} [delete]
func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的角色ID")
		return
	}

	if err := h.roleService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrRoleHasUsers) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "删除角色失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// AssignPermissions handles permission assignment to a role
// @Summary Assign permissions to role
// @Description Assign permissions to a role
// @Tags Roles
// @Accept json
// @Produce json
// @Param id path int true "Role ID"
// @Param request body service.AssignPermissionsRequest true "Permission assignment request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/roles/{id}/permissions [put]
func (h *RoleHandler) AssignPermissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的角色ID")
		return
	}

	var req service.AssignPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请选择要分配的权限")
		return
	}

	if err := h.roleService.AssignPermissions(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "分配权限失败")
		return
	}

	response.SuccessWithMessage(c, "权限分配成功", nil)
}

// GetAllPermissions handles get all permissions request
// @Summary Get all permissions
// @Description Get all permissions in tree structure
// @Tags Roles
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]service.PermissionTreeNode}
// @Failure 401 {object} response.Response
// @Router /api/permissions [get]
func (h *RoleHandler) GetAllPermissions(c *gin.Context) {
	permissions, err := h.roleService.GetAllPermissions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取权限列表失败")
		return
	}

	response.Success(c, permissions)
}

// AssignUserRoles handles role assignment to a user
// @Summary Assign roles to user
// @Description Assign roles to a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body service.AssignUserRolesRequest true "Role assignment request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/users/{id}/roles [put]
func (h *RoleHandler) AssignUserRoles(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	var req service.AssignUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请选择要分配的角色")
		return
	}

	if err := h.roleService.AssignUserRoles(c.Request.Context(), id, &req); err != nil {
		response.InternalError(c, "分配角色失败")
		return
	}

	response.SuccessWithMessage(c, "角色分配成功", nil)
}

// GetUserRoles handles get user roles request
// @Summary Get user roles
// @Description Get all role IDs for a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response{data=[]uint64}
// @Failure 400 {object} response.Response
// @Router /api/users/{id}/roles [get]
func (h *RoleHandler) GetUserRoles(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	roleIDs, err := h.roleService.GetUserRoles(c.Request.Context(), id)
	if err != nil {
		response.InternalError(c, "获取用户角色失败")
		return
	}

	response.Success(c, roleIDs)
}

// GetUserPermissions handles get user permissions request
// @Summary Get user permissions
// @Description Get all permissions for a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response{data=[]service.PermissionTreeNode}
// @Failure 400 {object} response.Response
// @Router /api/users/{id}/permissions [get]
func (h *RoleHandler) GetUserPermissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的用户ID")
		return
	}

	permissions, err := h.roleService.GetUserPermissions(c.Request.Context(), id)
	if err != nil {
		response.InternalError(c, "获取用户权限失败")
		return
	}

	response.Success(c, permissions)
}
