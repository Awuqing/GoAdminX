package service

import (
	"errors"

	"admin-server/model"
	"admin-server/repository"
)

type DepartmentService struct {
	deptRepo *repository.DepartmentRepository
}

func NewDepartmentService() *DepartmentService {
	return &DepartmentService{
		deptRepo: repository.NewDepartmentRepository(),
	}
}

// ListTree 获取部门树
func (s *DepartmentService) ListTree() ([]model.Department, error) {
	depts, err := s.deptRepo.ListAll()
	if err != nil {
		return nil, err
	}
	return buildDepartmentTree(depts, 0), nil
}

// GetByID 获取部门详情
func (s *DepartmentService) GetByID(id uint) (*model.Department, error) {
	return s.deptRepo.FindByID(id)
}

// Create 创建部门
func (s *DepartmentService) Create(req *model.DepartmentCreateRequest) error {
	dept := &model.Department{
		ParentID: req.ParentID,
		DeptName: req.DeptName,
		Leader:   req.Leader,
		Phone:    req.Phone,
		Email:    req.Email,
		Sort:     req.Sort,
		Status:   req.Status,
	}
	return s.deptRepo.Create(dept)
}

// Update 更新部门
func (s *DepartmentService) Update(id uint, req *model.DepartmentUpdateRequest) error {
	dept, err := s.deptRepo.FindByID(id)
	if err != nil {
		return errors.New("部门不存在")
	}

	dept.ParentID = req.ParentID
	dept.DeptName = req.DeptName
	dept.Leader = req.Leader
	dept.Phone = req.Phone
	dept.Email = req.Email
	dept.Sort = req.Sort
	if req.Status > 0 {
		dept.Status = req.Status
	}

	return s.deptRepo.Update(dept)
}

// Delete 删除部门
func (s *DepartmentService) Delete(id uint) error {
	return s.deptRepo.Delete(id)
}

// buildDepartmentTree 构建部门树
func buildDepartmentTree(depts []model.Department, parentID uint) []model.Department {
	var tree []model.Department
	for _, dept := range depts {
		if dept.ParentID == parentID {
			children := buildDepartmentTree(depts, dept.ID)
			dept.Children = children
			tree = append(tree, dept)
		}
	}
	return tree
}
