import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import ui from '@nuxt/ui/vue-plugin';

import AppLayout from '@/layouts/AppLayout.vue';
import RootLayout from '@/layouts/RootLayout.vue';

const standalonePages = ['Auth/', 'Preferences/', 'Error', 'Welcome', 'Forms/Public', 'Embed/'];

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Waystation` : 'Waystation'),
    progress: {
        color: 'var(--ui-secondary)',
    },
    layout: (name) =>
        standalonePages.some((prefix) => name.startsWith(prefix)) ? RootLayout : [RootLayout, AppLayout],
    withApp(app) {
        app.use(ui);
    },
});
