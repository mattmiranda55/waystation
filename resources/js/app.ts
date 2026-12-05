import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import Aura from '@primeuix/themes/aura';
import PrimeVue from 'primevue/config';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    withApp(app) {
        app.use(PrimeVue, { theme: { preset: Aura } });
    },
});
