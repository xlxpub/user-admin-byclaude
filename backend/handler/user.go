package handler

import (
	"net/http"
	"strconv"
	"user-admin/model"
	"user-admin/store"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户HTTP处理器
type UserHandler struct {
	store *store.UserStore
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler(s *store.UserStore) *UserHandler {
	return &UserHandler{store: s}
}

// RegisterRoutes 注册路由
func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/users", h.List)
	r.GET("/users/:id", h.Get)
	r.POST("/users", h.Create)
	r.PUT("/users/:id", h.Update)
	r.DELETE("/users/:id", h.Delete)
}

// List 分页查询用户列表
func (h *UserHandler) List(c *gin.Context) {
	var query model.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("参数错误: "+err.Error()))
		return
	}
	// 参数校验
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 10
	}

	result, err := h.store.List(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("查询失败"))
		return
	}
	c.JSON(http.StatusOK, model.OK(result))
}

// Get 获取单个用户
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("无效的用户ID"))
		return
	}

	user, err := h.store.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.Fail("用户不存在"))
		return
	}
	c.JSON(http.StatusOK, model.OK(user))
}

// Create 创建用户
func (h *UserHandler) Create(c *gin.Context) {
	var req model.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("参数错误: "+err.Error()))
		return
	}

	// 检查邮箱是否已存在
	exists, err := h.store.ExistsByEmail(req.Email, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("服务异常"))
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, model.Fail("邮箱已存在"))
		return
	}

	user := model.User{
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	}
	if err := h.store.Create(&user); err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("创建失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.OK(user))
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("无效的用户ID"))
		return
	}

	var req model.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("参数错误: "+err.Error()))
		return
	}

	// 检查用户是否存在
	user, err := h.store.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, model.Fail("用户不存在"))
		return
	}

	// 检查邮箱是否被其他用户占用
	exists, err := h.store.ExistsByEmail(req.Email, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("服务异常"))
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, model.Fail("邮箱已被占用"))
		return
	}

	user.Name = req.Name
	user.Email = req.Email
	user.Phone = req.Phone

	if err := h.store.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("更新失败"))
		return
	}
	c.JSON(http.StatusOK, model.OK(user))
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Fail("无效的用户ID"))
		return
	}

	// 检查用户是否存在
	if _, err := h.store.GetByID(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, model.Fail("用户不存在"))
		return
	}

	if err := h.store.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.Fail("删除失败"))
		return
	}
	c.JSON(http.StatusOK, model.OK(nil))
}
