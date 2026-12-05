<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';

const props = defineProps<{ error: { status: number; message: string } }>();

const pages: Record<number, { title: string; description: string; retry?: boolean }> = {
    404: { title: 'Page not found', description: 'The link may be old, or the page was moved or deleted.' },
    429: { title: 'Too many requests', description: 'Wait a minute, then try again.', retry: true },
    500: {
        title: 'Something went wrong on our end',
        description: 'The error was logged. Try again, and if it keeps happening, tell your Waystation admin.',
        retry: true,
    },
    503: {
        title: 'Waystation is down for maintenance',
        description: "It should be back in a few minutes. Nothing you've saved is lost.",
        retry: true,
    },
};

const page = computed(() => {
    if (props.error.status === 403) {
        // A 403's message is the policy's reason, which says more than generic copy.
        return {
            title: "You don't have access to this page",
            description: `${props.error.message} Ask an admin if you need access.`,
            retry: false,
        };
    }
    const known = pages[props.error.status];
    return known ? known : { title: props.error.message, description: 'Go back and try again.', retry: false };
});

const reload = () => window.location.reload();
const back = () => window.history.back();
</script>

<template>
    <Head :title="page.title" />

    <div class="flex min-h-screen flex-col bg-canvas px-6 py-8">
        <a href="/contacts" class="self-start" aria-label="Waystation home"><AppLogo :size="28" /></a>

        <main class="mx-auto flex w-full max-w-md flex-1 flex-col justify-center py-16">
            <p class="font-mono text-sm text-muted">Error {{ error.status }}</p>
            <h1 class="mt-2 text-2xl font-semibold tracking-tight text-pretty text-highlighted">{{ page.title }}</h1>
            <p class="mt-3 text-sm text-pretty text-muted">{{ page.description }}</p>

            <div class="mt-8 flex flex-wrap gap-2">
                <UButton v-if="page.retry" label="Try again" icon="i-lucide-rotate-cw" @click="reload" />
                <UButton
                    label="Go to contacts"
                    to="/contacts"
                    :color="page.retry ? 'neutral' : 'primary'"
                    :variant="page.retry ? 'outline' : 'solid'"
                />
                <UButton label="Go back" color="neutral" variant="ghost" @click="back" />
            </div>
        </main>
    </div>
</template>
