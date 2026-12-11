package policies

import (
	"app/models"
	"context"

	"go.laravel.com/auth"
)

func requires(ability models.Ability) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.HasAbility(ability))
	}
}
