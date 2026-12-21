import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import ui from '@nuxt/ui/vue-plugin';

import AppLayout from '@/layouts/AppLayout.vue';
import EmbedLayout from '@/layouts/EmbedLayout.vue';
import RootLayout from '@/layouts/RootLayout.vue';

const standalonePages = ['Auth/', 'Preferences/', 'Error', 'Forms/Public'];

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Waystation` : 'Waystation'),
    progress: {
        color: 'var(--ui-secondary)',
    },
    layout: (name) => {
        if (name.startsWith('Embed/')) {
            return [RootLayout, EmbedLayout];
        }

        return standalonePages.some((prefix) => name.startsWith(prefix)) ? RootLayout : [RootLayout, AppLayout];
    },
    withApp(app) {
        app.use(ui);
    },
});
