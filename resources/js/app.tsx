import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { LocaleProvider } from './i18n';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    withApp: (app, { page }) => <LocaleProvider locale={page.props.locale}>{app}</LocaleProvider>,
});
