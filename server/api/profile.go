package api

import (
	"admin-server/common"
	"admin-server/global"
	"admin-server/middleware"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type ProfileAPI struct{}

func NewProfileAPI() *ProfileAPI { return &ProfileAPI{} }

// GetProfile 获取个人信息
func (a *ProfileAPI) GetProfile(c *gin.Context) {
	userId := middleware.GetUserID(c)
	var user model.User
	if err := global.DB.Preload("Roles").Preload("Department").First(&user, userId).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "用户不存在")
		return
	}
	user.Password = ""
	common.OkWithData(c, user)
}

// UpdateProfile 更新个人信息
func (a *ProfileAPI) UpdateProfile(c *gin.Context) {
	userId := middleware.GetUserID(c)
	var req struct {
		Nickname string `json:"nickname"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Avatar   string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	if len(updates) > 0 {
		global.DB.Model(&model.User{}).Where("id = ?", userId).Updates(updates)
	}
	common.Ok(c)
}

// UpdateAvatar 更新头像
func (a *ProfileAPI) UpdateAvatar(c *gin.Context) {
	userId := middleware.GetUserID(c)
	var req struct {
		Avatar string `json:"avatar" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	global.DB.Model(&model.User{}).Where("id = ?", userId).Update("avatar", req.Avatar)
	common.Ok(c)
}
