package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
	"slices"
	"strconv"
	"testing"
)

func TestUsersHaveTheAbilitiesOfAllTheirRoles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.
		HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.ViewUsers))).
		HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.ViewUserRoles, models.EditUserRoles))))

	want := []models.Ability{models.ViewUsers, models.ViewUserRoles, models.EditUserRoles}
	if got := user.GrantedAbilities(); !slices.Equal(got, want) {
		t.Errorf("GrantedAbilities() = %v, want %v", got, want)
	}

	if user.HasAbility(models.CreateUserRoles) {
		t.Error("expected the user not to have an ability none of their roles grants")
	}
}

func TestSystemAdminsHaveEveryAbility(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.HasOne("roles", factories.UserRole.State(factories.SystemAdmin)))

	for _, definition := range models.Abilities {
		if !admin.HasAbility(definition.Ability) {
			t.Errorf("expected a system admin to have %q", definition.Ability)
		}
	}
}

func TestTheLoggedInUserIsLoadedWithTheirRoles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.ViewUsers))))

	found, err := models.Users{}.Find(client.Context(), strconv.FormatInt(user.ID, 10))
	if err != nil {
		t.Fatal(err)
	}

	if !found.HasAbility(models.ViewUsers) {
		t.Error("expected the found user to have the abilities of their roles")
	}
}

func TestUserRolePoliciesRequireTheirAbility(t *testing.T) {
	client := tests.New(t)
	role := client.Create(factories.UserRole)
	editor := client.Create(factories.User.HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.EditUserRoles))))
	viewer := client.Create(factories.User.HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.ViewUserRoles))))

	if err := policies.UpdateUserRole(&role)(client.Context(), &editor); err != nil {
		t.Errorf("expected an editor to update roles, got %v", err)
	}

	if err := policies.UpdateUserRole(&role)(client.Context(), &viewer); err == nil {
		t.Error("expected a viewer not to update roles")
	}
}

func TestPagesShareTheAbilitiesOfTheLoggedInUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.HasOne("roles", factories.UserRole.State(factories.WithAbilities(models.ViewUsers))))

	client.Get("/").AssertProp("auth.abilities", []string{})
	client.ActingAs(&user).Get("/").AssertProp("auth.abilities", []string{"users.view"})
}

func TestAbilityCatalogOnlyReferencesKnownAbilitiesAndGroups(t *testing.T) {
	abilities := map[models.Ability]bool{}
	for _, definition := range models.Abilities {
		abilities[definition.Ability] = true
	}

	groups := map[models.AbilityGroup]bool{}
	for _, definition := range models.AbilityGroups {
		groups[definition.Group] = true
	}

	for _, definition := range models.Abilities {
		if definition.DependsOn != "" && !abilities[definition.DependsOn] {
			t.Errorf("%q depends on unknown ability %q", definition.Ability, definition.DependsOn)
		}

		if !groups[definition.Group] {
			t.Errorf("%q is in unknown group %q", definition.Ability, definition.Group)
		}
	}

	for _, definition := range models.AbilityGroups {
		if definition.Parent != "" && !groups[definition.Parent] {
			t.Errorf("group %q has unknown parent %q", definition.Group, definition.Parent)
		}
	}
}
