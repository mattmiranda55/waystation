<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import {
    BellRing,
    Building2,
    FileCode2,
    Globe,
    ListFilter,
    LogOut,
    Menu,
    Send,
    Settings,
    ShieldBan,
    Upload,
    UserCog,
    Users,
    Webhook,
} from 'lucide-vue-next';
import Drawer from 'primevue/drawer';
import { ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import ThemeToggle from '@/components/ThemeToggle.vue';
import { initials } from '@/lib/format';

interface NavItem {
    label: string;
    href: string;
    icon: typeof Users;
    matches: string[];
    exact: boolean;
}

const page = usePage();
const mobileOpen = ref(false);

const crm: NavItem[] = [
    { label: 'Contacts', href: '/contacts', icon: Users, matches: ['/contacts'], exact: false },
    { label: 'Companies', href: '/companies', icon: Building2, matches: ['/companies'], exact: false },
    { label: 'Lists and segments', href: '/lists', icon: ListFilter, matches: ['/lists', '/segments'], exact: false },
];

const email: NavItem[] = [
    { label: 'Campaigns', href: '/campaigns', icon: Send, matches: ['/campaigns'], exact: false },
    { label: 'Templates', href: '/templates', icon: FileCode2, matches: ['/templates'], exact: false },
    { label: 'Suppressions', href: '/suppressions', icon: ShieldBan, matches: ['/suppressions'], exact: false },
    { label: 'Subscription types', href: '/subscription-types', icon: BellRing, matches: ['/subscription-types'], exact: false },
];

const admin: NavItem[] = [
    { label: 'Imports', href: '/imports', icon: Upload, matches: ['/imports'], exact: false },
    { label: 'Webhooks', href: '/webhooks', icon: Webhook, matches: ['/webhooks'], exact: false },
    { label: 'Sending domains', href: '/settings/sending-domains', icon: Globe, matches: ['/settings/sending-domains'], exact: false },
    { label: 'Users', href: '/settings/users', icon: UserCog, matches: ['/settings/users'], exact: false },
    { label: 'Settings', href: '/settings', icon: Settings, matches: ['/settings'], exact: true },
];

const groups = [
    { label: 'CRM', items: crm },
    { label: 'Email', items: email },
    { label: 'Admin', items: admin },
];

function isActive(item: NavItem) {
    const path = page.url.split('?')[0];
    if (item.exact) {
        return item.matches.includes(path);
    }

    return item.matches.some((href) => path === href || path.startsWith(`${href}/`));
}
</script>

<template>
    <div class="min-h-screen lg:grid lg:grid-cols-[236px_1fr]">
        <aside class="hidden border-r border-line bg-panel lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col">
            <div class="px-5 pt-5 pb-4">
                <Link href="/contacts" class="inline-flex"><AppLogo :size="26" /></Link>
            </div>
            <nav class="flex-1 overflow-y-auto px-3 pb-4">
                <div v-for="group in groups" :key="group.label" class="mt-3 first:mt-0">
                    <div class="px-2.5 pt-2 pb-1.5 font-mono text-[11px] tracking-wider text-muted uppercase">
                        {{ group.label }}
                    </div>
                    <Link
                        v-for="item in group.items"
                        :key="item.href"
                        :href="item.href"
                        class="relative flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm text-muted transition hover:bg-subtle hover:text-ink"
                        :class="isActive(item) && 'bg-subtle font-medium text-ink'"
                    >
                        <span
                            v-if="isActive(item)"
                            class="absolute inset-y-1.5 left-0 w-0.5 rounded-full bg-signal"
                            aria-hidden="true"
                        />
                        <component :is="item.icon" class="size-4 shrink-0" />
                        {{ item.label }}
                    </Link>
                </div>
            </nav>
            <div class="flex flex-col gap-3 border-t border-line p-3">
                <ThemeToggle />
                <div v-if="page.props.auth.user" class="flex items-center gap-2.5 px-1">
                    <span
                        class="grid size-7 shrink-0 place-items-center rounded-full bg-accent-soft text-[11px] font-semibold text-accent-soft-ink"
                    >
                        {{ initials(page.props.auth.user.name) }}
                    </span>
                    <div class="min-w-0 flex-1">
                        <div class="truncate text-sm font-medium">{{ page.props.auth.user.name }}</div>
                        <div class="truncate text-xs text-muted capitalize">{{ page.props.auth.user.role }}</div>
                    </div>
                    <Link href="/login" class="rounded p-1 text-muted hover:bg-subtle hover:text-ink" title="Sign out">
                        <LogOut class="size-4" />
                    </Link>
                </div>
            </div>
        </aside>

        <div class="sticky top-0 z-10 flex items-center justify-between border-b border-line bg-panel px-4 py-3 lg:hidden">
            <AppLogo :size="24" />
            <button
                type="button"
                class="rounded-md p-1.5 text-muted hover:bg-subtle"
                aria-label="Open menu"
                @click="mobileOpen = true"
            >
                <Menu class="size-5" />
            </button>
        </div>
        <Drawer v-model:visible="mobileOpen" header="Menu" class="w-72!">
            <nav class="flex flex-col">
                <template v-for="group in groups" :key="group.label">
                    <div class="px-2.5 pt-3 pb-1.5 font-mono text-[11px] tracking-wider text-muted uppercase">
                        {{ group.label }}
                    </div>
                    <Link
                        v-for="item in group.items"
                        :key="item.href"
                        :href="item.href"
                        class="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm"
                        :class="isActive(item) ? 'bg-subtle font-medium' : 'text-muted'"
                        @click="mobileOpen = false"
                    >
                        <component :is="item.icon" class="size-4" />
                        {{ item.label }}
                    </Link>
                </template>
            </nav>
            <div class="mt-6"><ThemeToggle /></div>
        </Drawer>

        <main class="min-w-0 px-4 py-6 sm:px-8 lg:py-8">
            <div class="mx-auto flex max-w-7xl flex-col gap-6">
                <slot />
            </div>
        </main>
    </div>
</template>
