<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui';
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import PageHeader from '@/components/PageHeader.vue';

const page = usePage();
const path = computed(() => page.url.split('?')[0]);

const tabs = [
    { label: 'General', to: '/settings', icon: 'i-lucide-sliders-horizontal' },
    { label: 'Users', to: '/settings/users', icon: 'i-lucide-user-cog' },
    { label: 'Fields and tags', to: '/settings/fields', icon: 'i-lucide-tags' },
    { label: 'Email sending', to: '/settings/email-sending', icon: 'i-lucide-mail-check' },
    { label: 'Subscription types', to: '/settings/subscription-types', icon: 'i-lucide-bell-ring' },
    { label: 'Webhooks', to: '/settings/webhooks', icon: 'i-lucide-webhook' },
    { label: 'Imports', to: '/settings/imports', icon: 'i-lucide-upload' },
];

const items = computed<NavigationMenuItem[]>(() =>
    tabs.map((tab) => ({
        ...tab,
        active: tab.to === '/settings' ? path.value === tab.to : path.value.startsWith(tab.to),
    })),
);
</script>

<template>
    <PageHeader title="Settings">
        <template v-if="$slots.actions" #actions><slot name="actions" /></template>
    </PageHeader>

    <UNavigationMenu
        :items="items"
        highlight
        class="-mt-2 border-b border-default"
        :ui="{ list: 'gap-1 overflow-x-auto', link: 'px-2.5 py-3' }"
    />

    <slot />
</template>
