package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type OrgHandler struct {
	userRepo *repository.UserRepo
}

func NewOrgHandler(userRepo *repository.UserRepo) *OrgHandler {
	return &OrgHandler{userRepo: userRepo}
}

func (h *OrgHandler) ListMembers(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	members, err := h.userRepo.ListByTenant(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取成员列表失败")
		return
	}
	response.Success(c, members)
}

func (h *OrgHandler) InviteMember(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var req struct {
		Email      string `json:"email" binding:"required,email"`
		Role       string `json:"role"`
		Department string `json:"department"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供有效的邮箱地址")
		return
	}

	if req.Role == "" {
		req.Role = "developer"
	}
	if req.Department == "" {
		req.Department = "技术部"
	}

	// Check existing
	existing, _ := h.userRepo.FindByEmail(req.Email)
	if existing != nil {
		response.Error(c, 409, "CONFLICT", "该邮箱已被注册")
		return
	}

	user := &model.User{
		TenantID:     tenantID,
		Email:        req.Email,
		Name:         req.Email[:len(req.Email)-len("@corp.com")], // temporary name
		Role:         req.Role,
		Department:   req.Department,
		Status:       string(model.UserInvited),
		PasswordHash: "", // no password for invited users
	}

	if err := h.userRepo.Create(user); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "邀请失败")
		return
	}

	response.Message(c, "邀请已发送")
}

func (h *OrgHandler) UpdateRole(c *gin.Context) {
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请指定角色")
		return
	}

	if err := h.userRepo.UpdateRole(c.Param("id"), model.OrgRole(req.Role)); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "更新角色失败")
		return
	}

	response.Message(c, "角色已更新")
}

func (h *OrgHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请指定状态")
		return
	}
	_ = apperror.ValidationError // keep import

	if err := h.userRepo.UpdateStatus(c.Param("id"), model.UserStatus(req.Status)); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "更新状态失败")
		return
	}

	response.Message(c, "状态已更新")
}

func (h *OrgHandler) RemoveMember(c *gin.Context) {
	if err := h.userRepo.Delete(c.Param("id")); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "删除成员失败")
		return
	}

	response.Message(c, "成员已删除")
}

func (h *OrgHandler) Permissions(c *gin.Context) {
	response.Success(c, model.DefaultRolePermissions)
}
