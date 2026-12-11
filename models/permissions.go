package models

type Ability string

const (
	ViewUsers    Ability = "users.view"
	CreateUsers  Ability = "users.create"
	EditUsers    Ability = "users.edit"
	DestroyUsers Ability = "users.destroy"

	ViewUserRoles    Ability = "user_roles.view"
	CreateUserRoles  Ability = "user_roles.create"
	EditUserRoles    Ability = "user_roles.edit"
	DestroyUserRoles Ability = "user_roles.destroy"

	ViewAccount Ability = "users.view_account"
	EditAccount Ability = "users.edit_account"
)

type AbilityGroup string

const (
	GroupUsersAndAbilities AbilityGroup = "users_and_abilities"
	GroupUsers             AbilityGroup = "users"
	GroupUserRoles         AbilityGroup = "user_roles"
	GroupOwnAccount        AbilityGroup = "own_account"
)

// AbilityDefinition describes an ability for the role editor. Labels are translated in the frontend,
// because lang:sync only collects texts that the frontend passes to t().
type AbilityDefinition struct {
	Ability   Ability      `json:"ability"`
	Group     AbilityGroup `json:"group"`
	DependsOn Ability      `json:"depends_on,omitzero"`
}

type AbilityGroupDefinition struct {
	Group  AbilityGroup `json:"group"`
	Parent AbilityGroup `json:"parent,omitzero"`
}

var Abilities = []AbilityDefinition{
	{Ability: ViewUsers, Group: GroupUsers},
	{Ability: CreateUsers, Group: GroupUsers, DependsOn: ViewUsers},
	{Ability: EditUsers, Group: GroupUsers, DependsOn: ViewUsers},
	{Ability: DestroyUsers, Group: GroupUsers, DependsOn: ViewUsers},

	{Ability: ViewUserRoles, Group: GroupUserRoles},
	{Ability: CreateUserRoles, Group: GroupUserRoles, DependsOn: ViewUserRoles},
	{Ability: EditUserRoles, Group: GroupUserRoles, DependsOn: ViewUserRoles},
	{Ability: DestroyUserRoles, Group: GroupUserRoles, DependsOn: ViewUserRoles},

	{Ability: ViewAccount, Group: GroupOwnAccount},
	{Ability: EditAccount, Group: GroupOwnAccount, DependsOn: ViewAccount},
}

var AbilityGroups = []AbilityGroupDefinition{
	{Group: GroupUsersAndAbilities},
	{Group: GroupUsers, Parent: GroupUsersAndAbilities},
	{Group: GroupUserRoles, Parent: GroupUsersAndAbilities},
	{Group: GroupOwnAccount, Parent: GroupUsersAndAbilities},
}
