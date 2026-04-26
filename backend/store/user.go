package store

import (
	"user-admin/model"

	"gorm.io/gorm"
)

// UserStore 用户数据访问层
type UserStore struct {
	db *gorm.DB
}

// NewUserStore 创建用户数据访问实例
func NewUserStore(db *gorm.DB) *UserStore {
	return &UserStore{db: db}
}

// Create 创建用户
func (s *UserStore) Create(user *model.User) error {
	return s.db.Create(user).Error
}

// GetByID 根据ID查询用户
func (s *UserStore) GetByID(id uint) (*model.User, error) {
	var user model.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户
func (s *UserStore) Update(user *model.User) error {
	return s.db.Save(user).Error
}

// Delete 删除用户
func (s *UserStore) Delete(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}

// List 分页查询用户列表，支持按姓名模糊搜索
func (s *UserStore) List(query model.PageQuery) (*model.PageResult, error) {
	var users []model.User
	var total int64

	tx := s.db.Model(&model.User{})

	// 模糊搜索
	if query.Keyword != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Keyword+"%")
	}

	// 查询总数
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Order("id DESC").Offset(offset).Limit(query.PageSize).Find(&users).Error; err != nil {
		return nil, err
	}

	return &model.PageResult{List: users, Total: total}, nil
}

// ExistsByEmail 检查邮箱是否已存在（排除指定ID）
func (s *UserStore) ExistsByEmail(email string, excludeID uint) (bool, error) {
	var count int64
	tx := s.db.Model(&model.User{}).Where("email = ?", email)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
