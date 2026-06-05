package service

import (
	"time"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/crypto"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type AuthService struct {
	userRepo *repository.UserRepo
	cfg      *config.Config
}

func NewAuthService(userRepo *repository.UserRepo, cfg *config.Config) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=6"`
	Name       string `json:"name" binding:"required"`
	TenantName string `json:"tenantName"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

func (s *AuthService) Login(req LoginRequest) (*AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, apperror.AuthError("邮箱或密码错误")
	}
	if user.Status != string(model.UserActive) {
		return nil, apperror.AuthError("账户不可用")
	}
	if !crypto.CheckPassword(req.Password, user.PasswordHash) {
		return nil, apperror.AuthError("邮箱或密码错误")
	}

	// Update last active
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	user.LastActive = &nowStr
	// We'd normally update this in DB, but skip for simplicity in find-based flow

	token, err := middleware.GenerateJWT(user.TenantID, user.ID, user.Role)
	if err != nil {
		return nil, apperror.InternalError("生成令牌失败")
	}

	return &AuthResponse{
		Token: token,
		User:  userToResponse(user),
	}, nil
}

func (s *AuthService) Register(req RegisterRequest) (*AuthResponse, error) {
	existing, _ := s.userRepo.FindByEmail(req.Email)
	if existing != nil {
		return nil, apperror.ConflictError("邮箱已被注册")
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, apperror.InternalError("密码加密失败")
	}

	tenantID := "tenant-" + randomID()
	user := &model.User{
		TenantID:     tenantID,
		Email:        req.Email,
		Name:         req.Name,
		Role:         string(model.RoleAdmin),
		PasswordHash: hash,
		Status:       string(model.UserActive),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, apperror.InternalError("创建用户失败")
	}

	token, err := middleware.GenerateJWT(user.TenantID, user.ID, user.Role)
	if err != nil {
		return nil, apperror.InternalError("生成令牌失败")
	}

	return &AuthResponse{
		Token: token,
		User:  userToResponse(user),
	}, nil
}

func (s *AuthService) GetMe(userID string) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

func (s *AuthService) ChangePassword(userID string, req ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return apperror.NotFoundError("用户")
	}

	if !crypto.CheckPassword(req.OldPassword, user.PasswordHash) {
		return apperror.AuthError("原密码错误")
	}

	hash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		return apperror.InternalError("密码加密失败")
	}

	return s.userRepo.UpdatePassword(userID, hash)
}

func userToResponse(u *model.User) map[string]interface{} {
	return map[string]interface{}{
		"id":       u.ID,
		"tenantId": u.TenantID,
		"email":    u.Email,
		"name":     u.Name,
		"role":     u.Role,
	}
}

func randomID() string {
	b := make([]byte, 8)
	chars := "abcdefghijklmnopqrstuvwxyz0123456789"
	for i := range b {
		b[i] = chars[time.Now().UnixNano()%int64(len(chars))]
	}
	return string(b)
}
