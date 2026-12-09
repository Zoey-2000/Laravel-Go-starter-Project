import { router, usePage } from '@inertiajs/react';
import { useTranslation } from 'react-i18next';

export default function LanguageSwitcher() {
    const { locale, supportedLocales } = usePage().props;
    const { t } = useTranslation();

    // Written out rather than built from the code, so lang:sync can find the texts.
    const names: Record<string, string> = { de: t('German'), en: t('English') };

    return (
        <select
            aria-label={t('Language')}
            value={locale}
            onChange={(event) =>
                router.put('/locale', { locale: event.target.value }, { preserveScroll: true, preserveState: true })
            }
            className="rounded border border-zinc-300 bg-white/70 px-1.5 py-0.5 text-[11px]"
        >
            {supportedLocales.map((code) => (
                <option key={code} value={code}>
                    {names[code] ?? code}
                </option>
            ))}
        </select>
    );
}
