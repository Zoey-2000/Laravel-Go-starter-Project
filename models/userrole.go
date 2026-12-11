package models

import (
	"time"

	"go.laravel.com/db"
)

type UserRole struct {
	ID            int64              `json:"id"`
	Name          string             `json:"name"`
	Permissions   db.JSON[[]Ability] `json:"permissions"`
	IsSystemAdmin bool               `json:"is_system_admin"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`

	Users []User `json:"users,omitzero" model:"belongs_to_many,table=user_user_roles"`
}
