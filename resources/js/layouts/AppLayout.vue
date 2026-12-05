<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui';
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import ThemeToggle from '@/components/ThemeToggle.vue';

const page = usePage();

const sections = [
    {
        label: 'CRM',
        links: [
            { label: 'Contacts', to: '/contacts', icon: 'i-lucide-users', matches: ['/contacts'] },
            { label: 'Companies', to: '/companies', icon: 'i-lucide-building-2', matches: ['/companies'] },
            {
                label: 'Lists and segments',
                to: '/lists',
                icon: 'i-lucide-list-filter',
                matches: ['/lists', '/segments'],
            },
        ],
    },
    {
        label: 'Email',
        links: [
            { label: 'Campaigns', to: '/campaigns', icon: 'i-lucide-send', matches: ['/campaigns'] },
            { label: 'Templates', to: '/templates', icon: 'i-lucide-file-code-2', matches: ['/templates'] },
            { label: 'Suppressions', to: '/suppressions', icon: 'i-lucide-shield-ban', matches: ['/suppressions'] },
            {
                label: 'Subscription types',
                to: '/subscription-types',
                icon: 'i-lucide-bell-ring',
                matches: ['/subscription-types'],
            },
        ],
    },
    {
        label: 'Admin',
        links: [
            { label: 'Imports', to: '/imports', icon: 'i-lucide-upload', matches: ['/imports'] },
            { label: 'Webhooks', to: '/webhooks', icon: 'i-lucide-webhook', matches: ['/webhooks'] },
            {
                label: 'Sending domains',
                to: '/settings/sending-domains',
                icon: 'i-lucide-globe',
                matches: ['/settings/sending-domains'],
            },
            { label: 'Users', to: '/settings/users', icon: 'i-lucide-user-cog', matches: ['/settings/users'] },
            { label: 'Settings', to: '/settings', icon: 'i-lucide-settings', matches: [] },
        ],
    },
];

const path = computed(() => page.url.split('?')[0]);

function isActive(to: string, matches: string[]) {
    if (path.value === to) {
        return true;
    }

    return matches.some((prefix) => path.value === prefix || path.value.startsWith(`${prefix}/`));
}

const items = computed<NavigationMenuItem[][]>(() =>
    sections.map((section) => [
        { label: section.label, type: 'label' },
        ...section.links.map(({ matches, ...link }) => ({ ...link, active: isActive(link.to, matches) })),
    ]),
);

const user = computed(() => page.props.auth.user);
</script>

<template>
    <UDashboardGroup>
        <UDashboardSidebar
            collapsible
            :default-size="16"
            :ui="{ header: 'h-16', footer: 'flex-col items-stretch gap-3 border-t border-default py-3' }"
        >
            <template #header="{ collapsed }">
                <Link href="/contacts" class="inline-flex px-1">
                    <AppLogo :size="26" :wordmark="!collapsed" />
                </Link>
            </template>

            <template #default="{ collapsed }">
                <UNavigationMenu
                    :collapsed="collapsed"
                    :items="items"
                    orientation="vertical"
                    tooltip
                    :ui="{
                        label: 'font-mono text-[11px] font-normal tracking-wider text-muted uppercase',
                        separator: 'hidden',
                        link: 'data-active:before:bg-elevated data-active:after:absolute data-active:after:inset-y-1.5 data-active:after:left-0 data-active:after:w-0.5 data-active:after:rounded-full data-active:after:bg-secondary',
                    }"
                />
            </template>

            <template #footer="{ collapsed }">
                <ThemeToggle v-if="!collapsed" />
                <div v-if="user" class="flex items-center gap-2.5">
                    <UAvatar :alt="user.name" size="sm" class="bg-primary/10 text-primary" />
                    <div v-if="!collapsed" class="min-w-0 flex-1">
                        <div class="truncate text-sm font-medium text-highlighted">{{ user.name }}</div>
                        <div class="truncate text-xs text-muted capitalize">{{ user.role }}</div>
                    </div>
                    <UTooltip v-if="!collapsed" text="Sign out">
                        <UButton to="/login" icon="i-lucide-log-out" color="neutral" variant="ghost" size="sm" />
                    </UTooltip>
                </div>
            </template>
        </UDashboardSidebar>

        <UDashboardPanel>
            <template #header>
                <UDashboardNavbar class="lg:hidden">
                    <template #title><AppLogo :size="24" /></template>
                </UDashboardNavbar>
            </template>
            <template #body>
                <div class="mx-auto flex w-full max-w-7xl flex-col gap-6 py-2">
                    <slot />
                </div>
            </template>
        </UDashboardPanel>
    </UDashboardGroup>
</template>
