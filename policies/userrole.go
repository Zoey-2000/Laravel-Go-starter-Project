package policies

import (
	"app/models"

	"go.laravel.com/auth"
)

func ViewAnyUserRole() auth.Ability[models.User] {
	return requires(models.ViewUserRoles)
}

func ViewUserRole(_ *models.UserRole) auth.Ability[models.User] {
	return requires(models.ViewUserRoles)
}

func CreateUserRole() auth.Ability[models.User] {
	return requires(models.CreateUserRoles)
}

func UpdateUserRole(_ *models.UserRole) auth.Ability[models.User] {
	return requires(models.EditUserRoles)
}

func DeleteUserRole(_ *models.UserRole) auth.Ability[models.User] {
	return requires(models.DestroyUserRoles)
}
