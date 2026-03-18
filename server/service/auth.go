package service

import (
	"errors"

	"admin-server/common"
	"admin-server/middleware"
	"admin-server/model"
	"admin-server/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
	menuRepo *repository.MenuRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
		menuRepo: repository.NewMenuRepository(),
	}
}

// Login 用户登录
func (s *AuthService) Login(req *model.UserLoginRequest) (string, *model.User, error) {
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	if user.Status != 1 {
		return "", nil, errors.New("用户已被禁用")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	// 生成Token
	token, err := middleware.GenerateToken(user.ID, user.Username, user.UUID)
	if err != nil {
		return "", nil, errors.New("Token生成失败")
	}

	return token, user, nil
}

// Logout 用户登出
func (s *AuthService) Logout(token string) error {
	return middleware.InvalidateToken(token)
}

// GetUserInfo 获取用户信息（含角色、权限、菜单）
func (s *AuthService) GetUserInfo(userID uint) (map[string]interface{}, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 获取角色ID列表
	roleIDs := make([]uint, len(user.Roles))
	roleKeys := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = role.ID
		roleKeys[i] = role.RoleKey
	}

	// 获取菜单
	var menus []model.Menu
	isAdmin := false
	for _, key := range roleKeys {
		if key == "admin" {
			isAdmin = true
			break
		}
	}

	if isAdmin {
		menus, err = s.menuRepo.ListAll()
	} else if len(roleIDs) > 0 {
		menus, err = s.menuRepo.ListByRoleIDs(roleIDs)
	}
	if err != nil {
		return nil, err
	}

	// 提取权限标识
	permissions := make([]string, 0)
	for _, menu := range menus {
		if menu.Permission != "" {
			permissions = append(permissions, menu.Permission)
		}
	}
	if isAdmin {
		permissions = []string{"*:*:*"}
	}

	// 构建菜单树
	menuTree := buildMenuTree(menus, 0)

	return map[string]interface{}{
		"user":        user,
		"roles":       roleKeys,
		"permissions": permissions,
		"menus":       menuTree,
	}, nil
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(userID uint, req *model.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("原密码错误")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	return s.userRepo.UpdatePassword(userID, string(hashedPassword))
}

// buildMenuTree 构建菜单树
func buildMenuTree(menus []model.Menu, parentID uint) []model.Menu {
	var tree []model.Menu
	for _, menu := range menus {
		if menu.ParentID == parentID {
			children := buildMenuTree(menus, menu.ID)
			menu.Children = children
			tree = append(tree, menu)
		}
	}
	return tree
}

// HashPassword 密码加密
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// 内部使用 - 在InitDefaultAdmin中使用
var _ = common.CodeSuccess
