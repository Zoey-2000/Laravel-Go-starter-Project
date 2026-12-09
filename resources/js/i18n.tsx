import { router } from '@inertiajs/react';
import { createInstance, type i18n } from 'i18next';
import { type ReactNode, useEffect, useState } from 'react';
import { I18nextProvider, initReactI18next } from 'react-i18next';

import de from './lang/de.json';
import en from './lang/en.json';

// Keep in sync with locale.Supported in handlers/locale/locale.go.
export const resources = {
    de: { translation: de },
    en: { translation: en },
} as const;

export type Locale = keyof typeof resources;

// A fresh instance per app, so SSR renders for different users never share a language.
function createI18n(locale: Locale): i18n {
    const instance = createInstance();

    void instance.use(initReactI18next).init({
        resources,
        lng: locale,
        // Keys are the English texts themselves, so English is the fallback for every other language.
        fallbackLng: 'en',
        // Texts may contain "." and ":", which would otherwise split them into nested keys and namespaces.
        keySeparator: false,
        nsSeparator: false,
        initAsync: false,
        // lang:sync adds missing translations as "", so those fall back to English until translated.
        returnEmptyString: false,
        interpolation: { escapeValue: false },
    });

    return instance;
}

export function LocaleProvider({ locale, children }: { locale: Locale; children: ReactNode }) {
    const [i18n] = useState(() => createI18n(locale));

    useEffect(() => {
        document.documentElement.lang = i18n.language;

        return router.on('navigate', (event) => {
            const next = event.detail.page.props.locale;

            if (next !== i18n.language) {
                void i18n.changeLanguage(next);
                document.documentElement.lang = next;
            }
        });
    }, [i18n]);

    return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}
