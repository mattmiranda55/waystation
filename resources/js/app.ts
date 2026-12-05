import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import PrimeVue from 'primevue/config';
import ConfirmationService from 'primevue/confirmationservice';
import ToastService from 'primevue/toastservice';
import Tooltip from 'primevue/tooltip';

import '@/composables/useTheme';
import AppLayout from '@/layouts/AppLayout.vue';
import Waystation from '@/theme/preset';

const standalonePages = ['Auth/', 'Preferences/', 'Error', 'Welcome'];

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#C2410C',
    },
    layout: (name) => (standalonePages.some((prefix) => name.startsWith(prefix)) ? undefined : AppLayout),
    withApp(app) {
        app.use(PrimeVue, {
            theme: {
                preset: Waystation,
                options: {
                    darkModeSelector: '.dark',
                    cssLayer: { name: 'primevue', order: 'theme, base, primevue, components, utilities' },
                },
            },
        });
        app.use(ToastService);
        app.use(ConfirmationService);
        app.directive('tooltip', Tooltip);
    },
});
