package models

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Roles []UserRole `json:"roles,omitzero" model:"belongs_to_many,table=user_user_roles"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// HasAbility needs the user's roles loaded, which Users.Find does for the logged-in user.
func (u User) HasAbility(ability Ability) bool {
	return slices.ContainsFunc(u.Roles, func(role UserRole) bool {
		return role.IsSystemAdmin || slices.Contains(role.Permissions.V, ability)
	})
}

func (u User) GrantedAbilities() []Ability {
	granted := make([]Ability, 0, len(Abilities))

	for _, definition := range Abilities {
		if u.HasAbility(definition.Ability) {
			granted = append(granted, definition.Ability)
		}
	}

	return granted
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
