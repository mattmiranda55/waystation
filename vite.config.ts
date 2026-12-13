import inertia from '@inertiajs/vite';
import ui from '@nuxt/ui/vite';
import vue from '@vitejs/plugin-vue';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'resources/js/types/*.d.ts'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: [
            '**/*.md',
            'resources/views/**',
            'resources/js/types/*.d.ts',
            '.claude/**',
            '.agents/skills/**',
            'skills-lock.json',
            'resources/api/**',
            'docs/api/**',
        ],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.ts'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        vue(),
        ui({
            router: 'inertia',
            ui: {
                colors: {
                    primary: 'station',
                    secondary: 'signal',
                    success: 'emerald',
                    info: 'blue',
                    warning: 'amber',
                    error: 'red',
                    neutral: 'mist',
                },
                table: {
                    slots: {
                        thead: 'bg-elevated/60',
                        th: 'py-2 text-xs',
                        td: 'py-3 whitespace-nowrap',
                        empty: 'py-10',
                    },
                },
            },
            icon: { clientBundle: { scan: true } },
            autoImport: { dts: 'resources/js/types/auto-imports.d.ts' },
            components: { dts: 'resources/js/types/components.d.ts' },
        }),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
