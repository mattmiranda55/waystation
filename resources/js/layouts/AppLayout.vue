<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui';
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import ThemeToggle from '@/components/ThemeToggle.vue';

interface NavLink {
    label: string;
    to: string;
    icon: string;
    matches: string[];
}

interface NavSection {
    label: string;
    icon: string;
    links: NavLink[];
}

const page = usePage();

const sections: NavSection[] = [
    {
        label: 'CRM',
        icon: 'i-lucide-users',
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
        label: 'Sales',
        icon: 'i-lucide-route',
        links: [
            { label: 'Sequences', to: '/sequences', icon: 'i-lucide-route', matches: ['/sequences'] },
            { label: 'Tasks', to: '/tasks', icon: 'i-lucide-list-checks', matches: ['/tasks'] },
        ],
    },
    {
        label: 'Email',
        icon: 'i-lucide-mail',
        links: [
            { label: 'Campaigns', to: '/campaigns', icon: 'i-lucide-send', matches: ['/campaigns'] },
            { label: 'Templates', to: '/templates', icon: 'i-lucide-file-code-2', matches: ['/templates'] },
            { label: 'Suppressions', to: '/suppressions', icon: 'i-lucide-shield-ban', matches: ['/suppressions'] },
        ],
    },
];

const settingsLink: NavLink = { label: 'Settings', to: '/settings', icon: 'i-lucide-settings', matches: ['/settings'] };

const path = computed(() => page.url.split('?')[0]);

function isActive(link: NavLink) {
    return link.matches.some((prefix) => path.value === prefix || path.value.startsWith(`${prefix}/`));
}

function toItem({ matches, ...link }: NavLink): NavigationMenuItem {
    return { ...link, active: isActive({ matches, ...link }) };
}

const expandedItems = computed<NavigationMenuItem[][]>(() => [
    ...sections.map((section) => [{ label: section.label, type: 'label' as const }, ...section.links.map(toItem)]),
    [toItem(settingsLink)],
]);

const collapsedItems = computed<NavigationMenuItem[][]>(() => [
    sections.map((section) => ({
        label: section.label,
        icon: section.icon,
        active: section.links.some(isActive),
        children: section.links.map(toItem),
    })),
    [toItem(settingsLink)],
]);

const user = computed(() => page.props.auth.user);
</script>

<template>
    <UDashboardGroup unit="rem">
        <UDashboardSidebar
            collapsible
            :default-size="16"
            :min-size="14"
            :max-size="20"
            :collapsed-size="4"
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
                    :items="collapsed ? collapsedItems : expandedItems"
                    orientation="vertical"
                    tooltip
                    popover
                    :ui="{
                        label: 'font-mono text-[11px] font-normal tracking-wider text-muted uppercase',
                        separator: collapsed ? 'my-2' : 'hidden',
                        link: 'data-active:before:bg-elevated data-active:after:absolute data-active:after:inset-y-1.5 data-active:after:left-0 data-active:after:w-0.5 data-active:after:rounded-full data-active:after:bg-secondary',
                    }"
                />
            </template>

            <template #footer="{ collapsed }">
                <ThemeToggle v-if="!collapsed" />
                <div v-if="user" class="flex items-center gap-2.5" :class="collapsed && 'justify-center'">
                    <UTooltip text="Your account" :content="{ side: 'right' }">
                        <Link href="/account" class="shrink-0">
                            <UAvatar :alt="user.name" size="sm" class="bg-primary/10 text-primary" />
                        </Link>
                    </UTooltip>
                    <Link v-if="!collapsed" href="/account" class="min-w-0 flex-1">
                        <div class="truncate text-sm font-medium text-highlighted">{{ user.name }}</div>
                        <div class="truncate text-xs text-muted capitalize">{{ user.role }}</div>
                    </Link>
                    <UTooltip v-if="!collapsed" text="Sign out">
                        <UButton to="/login" icon="i-lucide-log-out" color="neutral" variant="ghost" size="sm" />
                    </UTooltip>
                </div>
                <UDashboardSidebarCollapse
                    :class="collapsed ? 'self-center' : 'self-start'"
                    :label="collapsed ? undefined : 'Collapse'"
                />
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
