package model

type Tenant struct {
	ID        string `db:"id" json:"id"`
	Name      string `db:"name" json:"name"`
	Plan      string `db:"plan" json:"plan"`
	CreatedAt string `db:"created_at" json:"createdAt"`
}
