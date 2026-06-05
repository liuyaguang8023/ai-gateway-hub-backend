package repository

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"time"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type UserRepo struct{ db *sqlx.DB }

func NewUserRepo(db *sqlx.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	var u model.User
	err := r.db.Get(&u, "SELECT * FROM users WHERE email = ?", email)
	if err != nil { return nil, err }
	return &u, nil
}

func (r *UserRepo) FindByID(id string) (*model.User, error) {
	var u model.User
	err := r.db.Get(&u, "SELECT * FROM users WHERE id = ?", id)
	if err != nil { return nil, err }
	return &u, nil
}

func (r *UserRepo) ListByTenant(tenantID string) ([]model.OrgMember, error) {
	var users []model.User
	err := r.db.Select(&users, "SELECT * FROM users WHERE tenant_id = ? ORDER BY created_at DESC", tenantID)
	if err != nil { return nil, err }

	members := make([]model.OrgMember, len(users))
	for i, u := range users {
		lastActive := "—"
		if u.LastActive != nil && *u.LastActive != "" {
			lastActive = *u.LastActive
		}
		members[i] = model.OrgMember{
			ID: u.ID, Name: u.Name, Email: u.Email,
			Role: model.OrgRole(u.Role), Department: u.Department,
			Status: model.UserStatus(u.Status), LastActive: lastActive,
		}
	}
	return members, nil
}

func (r *UserRepo) Create(user *model.User) error {
	if user.ID == "" { user.ID = uuid.New().String() }
	if user.CreatedAt == "" { user.CreatedAt = time.Now().Format("2006-01-02 15:04:05") }
	_, err := r.db.Exec(
		"INSERT INTO users (id, tenant_id, email, name, role, password_hash, department, status, last_active, created_at) VALUES (?,?,?,?,?,?,?,?,?,?)",
		user.ID, user.TenantID, user.Email, user.Name, user.Role, user.PasswordHash, user.Department, user.Status, user.LastActive, user.CreatedAt,
	)
	return err
}

func (r *UserRepo) UpdateRole(id string, role model.OrgRole) error {
	_, err := r.db.Exec("UPDATE users SET role = ? WHERE id = ?", role, id)
	return err
}

func (r *UserRepo) UpdateStatus(id string, status model.UserStatus) error {
	_, err := r.db.Exec("UPDATE users SET status = ? WHERE id = ?", status, id)
	return err
}

func (r *UserRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *UserRepo) UpdatePassword(id, hash string) error {
	_, err := r.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", hash, id)
	return err
}

func (r *UserRepo) CountByTenant(tenantID string) (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM users WHERE tenant_id = ?", tenantID)
	return count, err
}

func (r *UserRepo) CountActiveByTenant(tenantID string) (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM users WHERE tenant_id = ? AND status = 'active'", tenantID)
	return count, err
}
