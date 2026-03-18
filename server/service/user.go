package service

import (
	"errors"

	"admin-server/model"
	"admin-server/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
		roleRepo: repository.NewRoleRepository(),
	}
}

// List 获取用户列表
func (s *UserService) List(page, pageSize int, keyword string, deptID uint, status int) ([]model.User, int64, error) {
	return s.userRepo.List(page, pageSize, keyword, deptID, status)
}

// GetByID 获取用户详情
func (s *UserService) GetByID(id uint) (*model.User, error) {
	return s.userRepo.FindByID(id)
}

// Create 创建用户
func (s *UserService) Create(req *model.UserCreateRequest) error {
	// 检查用户名是否已存在
	if s.userRepo.ExistsByUsername(req.Username) {
		return errors.New("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return errors.New("密码加密失败")
	}

	user := &model.User{
		UUID:         GenerateUUID(),
		Username:     req.Username,
		Password:     hashedPassword,
		Nickname:     req.Nickname,
		Email:        req.Email,
		Phone:        req.Phone,
		Status:       req.Status,
		DepartmentID: req.DepartmentID,
	}

	if err := s.userRepo.Create(user); err != nil {
		return err
	}

	// 分配角色
	if len(req.RoleIDs) > 0 {
		roles, err := s.roleRepo.FindByIDs(req.RoleIDs)
		if err != nil {
			return err
		}
		return s.userRepo.SetRoles(user.ID, roles)
	}

	return nil
}

// Update 更新用户
func (s *UserService) Update(id uint, req *model.UserUpdateRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}

	user.Nickname = req.Nickname
	user.Email = req.Email
	user.Phone = req.Phone
	if req.Status > 0 {
		user.Status = req.Status
	}
	if req.DepartmentID > 0 {
		user.DepartmentID = req.DepartmentID
	}

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	// 更新角色
	if req.RoleIDs != nil {
		roles, err := s.roleRepo.FindByIDs(req.RoleIDs)
		if err != nil {
			return err
		}
		return s.userRepo.SetRoles(id, roles)
	}

	return nil
}

// Delete 删除用户
func (s *UserService) Delete(id uint) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}
	if user.Username == "admin" {
		return errors.New("不能删除超级管理员")
	}
	return s.userRepo.Delete(id)
}

// UpdateStatus 更新用户状态
func (s *UserService) UpdateStatus(id uint, status int) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}
	if user.Username == "admin" {
		return errors.New("不能禁用超级管理员")
	}
	return s.userRepo.UpdateStatus(id, status)
}

// ResetPassword 重置密码
func (s *UserService) ResetPassword(id uint) error {
	hashedPassword, err := HashPassword("123456")
	if err != nil {
		return errors.New("密码加密失败")
	}
	return s.userRepo.UpdatePassword(id, hashedPassword)
}
