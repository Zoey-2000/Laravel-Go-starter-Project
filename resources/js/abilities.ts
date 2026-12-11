import { usePage } from '@inertiajs/react';

// Mirrors the Ability constants in models/permissions.go.
export type Ability =
    | 'users.view'
    | 'users.create'
    | 'users.edit'
    | 'users.destroy'
    | 'user_roles.view'
    | 'user_roles.create'
    | 'user_roles.edit'
    | 'user_roles.destroy'
    | 'users.view_account'
    | 'users.edit_account';

// Only decides what to show: every handler still authorizes the action itself.
export function useCan(): (ability: Ability) => boolean {
    const { abilities } = usePage().props.auth;

    return (ability) => abilities.includes(ability);
}
