package model

type User struct {
	ID           string  `db:"id" json:"id"`
	TenantID     string  `db:"tenant_id" json:"tenantId"`
	Email        string  `db:"email" json:"email"`
	Name         string  `db:"name" json:"name"`
	Role         string  `db:"role" json:"role"`
	PasswordHash string  `db:"password_hash" json:"-"`
	Department   string  `db:"department" json:"department"`
	Status       string  `db:"status" json:"status"`
	LastActive   *string `db:"last_active" json:"lastActive"`
	CreatedAt    string  `db:"created_at" json:"createdAt"`
}

// OrgMember is the public-facing user representation (no password hash).
type OrgMember struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	Role       OrgRole    `json:"role"`
	Department string     `json:"department"`
	Status     UserStatus `json:"status"`
	LastActive string     `json:"lastActive"`
}

// RolePermissions defines permissions for each role.
type RolePermissions struct {
	Label       string   `json:"label"`
	Desc        string   `json:"desc"`
	Permissions []string `json:"permissions"`
}

var DefaultRolePermissions = map[OrgRole]RolePermissions{
	RoleAdmin: {
		Label: "管理员",
		Desc:  "完全访问权限",
		Permissions: []string{
			"管理 Provider", "管理模型", "管理 API Key",
			"管理组织成员", "查看成本", "查看审计日志", "修改系统设置",
		},
	},
	RoleManager: {
		Label: "管理者",
		Desc:  "管理与查看权限",
		Permissions: []string{
			"管理模型", "管理 API Key", "查看成本", "查看审计日志", "修改部分设置",
		},
	},
	RoleDeveloper: {
		Label: "开发者",
		Desc:  "开发与调用权限",
		Permissions: []string{
			"调用 API", "管理自己的 API Key", "查看成本（本部门）",
		},
	},
	RoleViewer: {
		Label: "观察者",
		Desc:  "只读权限",
		Permissions: []string{
			"查看 Dashboard", "查看成本", "查看审计日志",
		},
	},
}
