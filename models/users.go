package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users loads the logged-in user together with their roles, so permission checks need no further queries.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().With("roles").Find(ctx, id)

	return auth.Found(&user, err)
}
