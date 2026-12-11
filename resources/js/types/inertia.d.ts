import type { Ability } from '../abilities';
import type { Locale } from '../i18n';

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            locale: Locale;
            supportedLocales: Locale[];
            auth: {
                abilities: Ability[];
            };
        };
    }
}
