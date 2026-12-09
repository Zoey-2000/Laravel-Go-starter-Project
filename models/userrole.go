package models

import "go.laravel.com/db"

type UserRole struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Permissions db.JSON[[]string] `json:"permissions"`

	Users []User `json:"users,omitzero" model:"belongs_to_many,table=user_user_roles"`
}
