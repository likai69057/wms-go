package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	ctxpkg "wms/internal/pkg/context"
	"wms/internal/pkg/logger"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// CurrentUserResponse represents the current user info with permissions
type CurrentUserResponse struct {
	ID          uint64                        `json:"id"`
	Username    string                        `json:"username"`
	Name        string                        `json:"name"`
	Phone       string                        `json:"phone"`
	Roles       []string                      `json:"roles"`
	Permissions []*service.PermissionTreeNode `json:"permissions"`
}

// AuthHandler handles authentication related requests
type AuthHandler struct {
	authService *service.AuthService
	roleService *service.RoleService
	userService *service.UserService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(),
		roleService: service.NewRoleService(),
		userService: service.NewUserService(),
	}
}

// Login handles user login
// @Summary User login
// @Description Authenticate user with username and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body service.LoginRequest true "Login credentials"
// @Success 200 {object} response.Response{data=service.LoginResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请输入用户名和密码")
		return
	}

	result, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Login failed for user %s: %v", req.Username, err)
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Unauthorized(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrUserDisabled) {
			response.Unauthorized(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrDatabaseNotConnected) {
			response.InternalError(c, err.Error())
			return
		}
		response.InternalError(c, "登录失败，请稍后重试")
		return
	}

	response.Success(c, result)
}

// Logout handles user logout
// @Summary User logout
// @Description Logout current user
// @Tags Auth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// In a stateless JWT implementation, logout is handled client-side
	// by removing the token. Server-side, we can optionally blacklist the token
	// using Redis, but for simplicity, we just return success.
	response.SuccessWithMessage(c, "登出成功", nil)
}

// ChangePassword handles password change
// @Summary Change password
// @Description Change current user's password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body service.ChangePasswordRequest true "Password change request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请输入原密码和新密码")
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID := ctxpkg.GetUserID(c.Request.Context())
	if userID == 0 {
		response.Unauthorized(c, "请先登录")
		return
	}

	err := h.authService.ChangePassword(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrOldPasswordIncorrect) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrUserNotFound) {
			response.Unauthorized(c, err.Error())
			return
		}
		response.InternalError(c, "修改密码失败，请稍后重试")
		return
	}

	response.SuccessWithMessage(c, "密码修改成功", nil)
}

// GetCurrentUser handles get current user info request
// @Summary Get current user info
// @Description Get current logged-in user information with roles and permissions
// @Tags Auth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=CurrentUserResponse}
// @Failure 401 {object} response.Response
// @Router /api/auth/user [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID := ctxpkg.GetUserID(c.Request.Context())
	if userID == 0 {
		response.Unauthorized(c, "请先登录")
		return
	}

	// Get user info
	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Unauthorized(c, "用户不存在")
			return
		}
		response.InternalError(c, "获取用户信息失败")
		return
	}

	// Get user roles
	roleIDs, err := h.roleService.GetUserRoles(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "获取用户角色失败")
		return
	}

	// Get role names
	var roleNames []string
	for _, roleID := range roleIDs {
		role, err := h.roleService.GetByID(c.Request.Context(), roleID)
		if err == nil {
			roleNames = append(roleNames, role.Name)
		}
	}

	// Get user permissions
	permissions, err := h.roleService.GetUserPermissions(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "获取用户权限失败")
		return
	}

	response.Success(c, &CurrentUserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Name:        user.Name,
		Phone:       user.Phone,
		Roles:       roleNames,
		Permissions: permissions,
	})
}
