package api

import (
	"admin-server/common"
	"admin-server/middleware"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type AuthAPI struct {
	authService *service.AuthService
}

func NewAuthAPI() *AuthAPI {
	return &AuthAPI{
		authService: service.NewAuthService(),
	}
}

// Login 用户登录
// @Summary 用户登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body model.UserLoginRequest true "登录信息"
// @Success 200 {object} common.Response
// @Router /api/v1/auth/login [post]
func (a *AuthAPI) Login(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	token, user, err := a.authService.Login(&req)
	if err != nil {
		common.Fail(c, common.CodePasswordError, err.Error())
		return
	}

	common.Success(c, gin.H{
		"token": token,
		"user":  user,
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Tags 认证
// @Security Bearer
// @Success 200 {object} common.Response
// @Router /api/v1/auth/logout [post]
func (a *AuthAPI) Logout(c *gin.Context) {
	token, exists := c.Get("token")
	if !exists {
		common.SuccessWithMessage(c, "登出成功")
		return
	}

	if err := a.authService.Logout(token.(string)); err != nil {
		common.Fail(c, common.CodeInternalError, "登出失败")
		return
	}

	common.SuccessWithMessage(c, "登出成功")
}

// GetUserInfo 获取当前用户信息
// @Summary 获取当前用户信息
// @Tags 认证
// @Security Bearer
// @Success 200 {object} common.Response
// @Router /api/v1/auth/info [get]
func (a *AuthAPI) GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	info, err := a.authService.GetUserInfo(userID)
	if err != nil {
		common.Fail(c, common.CodeInternalError, err.Error())
		return
	}
	common.Success(c, info)
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Tags 认证
// @Security Bearer
// @Accept json
// @Produce json
// @Param body body model.ChangePasswordRequest true "密码信息"
// @Success 200 {object} common.Response
// @Router /api/v1/auth/password [put]
func (a *AuthAPI) ChangePassword(c *gin.Context) {
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, "参数错误: "+err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if err := a.authService.ChangePassword(userID, &req); err != nil {
		common.Fail(c, common.CodePasswordError, err.Error())
		return
	}

	common.SuccessWithMessage(c, "密码修改成功")
}
