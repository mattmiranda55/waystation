<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui';
import { Link, router, useHttp, usePage } from '@inertiajs/vue3';
import { useIntervalFn } from '@vueuse/core';
import { computed, ref, watch } from 'vue';

import BrandLogo from '@/components/BrandLogo.vue';
import GlobalSearch from '@/components/GlobalSearch.vue';
import NotificationBell from '@/components/NotificationBell.vue';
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
            { label: 'Leads', to: '/leads', icon: 'i-lucide-inbox', matches: ['/leads'] },
            { label: 'Sequences', to: '/sequences', icon: 'i-lucide-route', matches: ['/sequences'] },
            {
                label: 'Sales templates',
                to: '/sales-templates',
                icon: 'i-lucide-library',
                matches: ['/sales-templates'],
            },
            { label: 'Tasks', to: '/tasks', icon: 'i-lucide-list-checks', matches: ['/tasks'] },
            { label: 'Forms', to: '/forms', icon: 'i-lucide-clipboard-list', matches: ['/forms'] },
        ],
    },
    {
        label: 'Email',
        icon: 'i-lucide-mail',
        links: [
            { label: 'Broadcasts', to: '/broadcasts', icon: 'i-lucide-send', matches: ['/broadcasts'] },
            { label: 'Drip campaigns', to: '/drip-campaigns', icon: 'i-lucide-droplets', matches: ['/drip-campaigns'] },
            { label: 'Templates', to: '/templates', icon: 'i-lucide-file-code-2', matches: ['/templates'] },
            { label: 'Suppressions', to: '/suppressions', icon: 'i-lucide-shield-ban', matches: ['/suppressions'] },
        ],
    },
    {
        label: 'Reports',
        icon: 'i-lucide-chart-line',
        links: [
            { label: 'Analytics', to: '/analytics', icon: 'i-lucide-chart-line', matches: ['/analytics'] },
            { label: 'Dashboards', to: '/dashboards', icon: 'i-lucide-layout-dashboard', matches: ['/dashboards'] },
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

const user = computed(() => page.props.auth.user);

const unread = ref(page.props.unread);
watch(
    () => page.props.unread,
    (count) => (unread.value = count),
);

// Each visit brings a fresh count. This covers a page left open.
const unreadCheck = useHttp<Record<string, never>, { unread: number }>('get', '/notifications', {});
useIntervalFn(() => {
    if (user.value && !document.hidden) {
        unreadCheck.submit({ onSuccess: (result) => (unread.value = result.unread) });
    }
}, 60_000);

const settingsItems = computed(() => (user.value && user.value.role === 'admin' ? [[toItem(settingsLink)]] : []));

const expandedItems = computed<NavigationMenuItem[][]>(() => [
    ...sections.map((section) => [{ label: section.label, type: 'label' as const }, ...section.links.map(toItem)]),
    ...settingsItems.value,
]);

const searchPages = computed(() => [
    ...sections.flatMap((section) => section.links),
    ...(user.value && user.value.role === 'admin' ? [settingsLink] : []),
]);

const collapsedItems = computed<NavigationMenuItem[][]>(() => [
    sections.map((section) => ({
        label: section.label,
        icon: section.icon,
        active: section.links.some(isActive),
        children: section.links.map(toItem),
    })),
    ...settingsItems.value,
]);
</script>

<template>
    <a
        href="#main"
        class="sr-only z-50 rounded-md bg-default px-3 py-2 text-sm font-medium text-highlighted ring ring-primary focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
    >
        Skip to content
    </a>
    <UDashboardGroup unit="rem">
        <UDashboardSidebar
            collapsible
            :default-size="16"
            :min-size="14"
            :max-size="20"
            :collapsed-size="4"
            :ui="{
                header: 'h-16',
                footer: 'flex-col items-stretch gap-3 border-t border-default py-3',
                content: 'max-w-64 sm:max-w-64',
            }"
        >
            <template #header="{ collapsed }">
                <div class="flex min-w-0 flex-1 items-center justify-between gap-2">
                    <Link href="/contacts" class="inline-flex px-1" aria-label="Home">
                        <BrandLogo :size="26" :wordmark="!collapsed" />
                    </Link>
                    <div v-if="!collapsed" class="flex items-center gap-1">
                        <NotificationBell v-if="user" v-model:unread="unread" />
                        <ThemeToggle />
                    </div>
                </div>
            </template>

            <template #default="{ collapsed }">
                <GlobalSearch v-if="user" :collapsed="Boolean(collapsed)" :pages="searchPages" />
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
                <div v-if="user" class="flex items-center gap-2.5" :class="collapsed && 'justify-center'">
                    <UTooltip text="Your account" :content="{ side: 'right' }">
                        <Link href="/account" class="shrink-0" aria-label="Your account">
                            <UAvatar :alt="user.name" size="sm" class="bg-primary/10 text-primary" />
                        </Link>
                    </UTooltip>
                    <Link v-if="!collapsed" href="/account" class="min-w-0 flex-1">
                        <div class="truncate text-sm font-medium text-highlighted">{{ user.name }}</div>
                        <div class="truncate text-xs text-muted capitalize">{{ user.role }}</div>
                    </Link>
                    <UTooltip v-if="!collapsed" text="Sign out">
                        <UButton
                            icon="i-lucide-log-out"
                            color="neutral"
                            variant="ghost"
                            size="sm"
                            aria-label="Sign out"
                            @click="router.post('/logout')"
                        />
                    </UTooltip>
                </div>
                <div class="flex flex-col gap-3" :class="collapsed ? 'items-center' : 'items-start'">
                    <!-- The collapsed header has no room beside the logo. -->
                    <template v-if="collapsed">
                        <NotificationBell v-if="user" v-model:unread="unread" />
                        <ThemeToggle />
                    </template>
                    <UDashboardSidebarCollapse />
                </div>
            </template>
        </UDashboardSidebar>

        <UDashboardPanel>
            <template #header>
                <UDashboardNavbar class="lg:hidden">
                    <template #title><BrandLogo :size="24" /></template>
                    <template #right><NotificationBell v-if="user" v-model:unread="unread" /></template>
                </UDashboardNavbar>
            </template>
            <template #body>
                <main id="main" class="mx-auto flex w-full max-w-7xl flex-col gap-6 py-2" tabindex="-1">
                    <slot />
                </main>
            </template>
        </UDashboardPanel>
    </UDashboardGroup>
</template>
