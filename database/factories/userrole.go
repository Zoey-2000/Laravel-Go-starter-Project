package factories

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/factory"
)

var UserRole = factory.New(func(fake *factory.Faker) models.UserRole {
	return models.UserRole{
		Name:        fake.Unique().Word(),
		Permissions: db.NewJSON([]models.Ability{}),
	}
})

func WithAbilities(abilities ...models.Ability) func(*factory.Faker, *models.UserRole) {
	return func(_ *factory.Faker, role *models.UserRole) {
		role.Permissions = db.NewJSON(abilities)
	}
}

func SystemAdmin(_ *factory.Faker, role *models.UserRole) {
	role.IsSystemAdmin = true
}
