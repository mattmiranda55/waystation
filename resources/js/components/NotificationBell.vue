<script setup lang="ts">
import { Link, useHttp } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

import { formatDateTime, plural } from '@/lib/format';

type Kind = 'lead' | 'reply' | 'mailbox' | 'import';

interface Notification {
    id: number;
    kind: Kind;
    title: string;
    detail: string | null;
    read_at: string | null;
    created_at: string;
}

const unread = defineModel<number>('unread', { required: true });

const icons: Record<Kind, string> = {
    lead: 'i-lucide-inbox',
    reply: 'i-lucide-reply',
    mailbox: 'i-lucide-unplug',
    import: 'i-lucide-upload',
};

const toast = useToast();
const open = ref(false);
const failed = ref(false);
const notifications = ref<Notification[] | null>(null);

const list = useHttp<Record<string, never>, { unread: number; notifications: Notification[] }>(
    'get',
    '/notifications',
    {},
);
const readAll = useHttp<Record<string, never>>('post', '/notification-reads', {});

function load() {
    failed.value = false;
    list.submit({
        onSuccess: (result) => {
            notifications.value = result.notifications;
            unread.value = result.unread;
        },
        onHttpException: () => (failed.value = true),
        onNetworkError: () => (failed.value = true),
    });
}

watch(open, (isOpen) => isOpen && load());

function showReadError() {
    toast.add({ title: "Notifications weren't marked as read. Try again.", color: 'error' });
}

function markAllRead() {
    readAll.submit({
        onSuccess: () => {
            unread.value = 0;
            load();
        },
        onHttpException: showReadError,
        onNetworkError: showReadError,
    });
}
</script>

<template>
    <UPopover v-model:open="open" :content="{ align: 'start', collisionPadding: 12 }">
        <UButton
            color="neutral"
            variant="ghost"
            size="sm"
            square
            :aria-label="unread > 0 ? `Notifications, ${unread} unread` : 'Notifications'"
        >
            <UChip :show="unread > 0" :text="unread > 99 ? '99+' : unread" size="2xl" color="error">
                <UIcon name="i-lucide-bell" class="size-4" />
            </UChip>
        </UButton>

        <template #content>
            <div class="w-80 max-w-[calc(100vw-1.5rem)]">
                <div class="flex min-h-12 items-center justify-between gap-2 border-b border-default px-4 py-2">
                    <h2 class="text-sm font-medium text-highlighted">Notifications</h2>
                    <UButton
                        v-if="unread > 0"
                        label="Mark all as read"
                        color="neutral"
                        variant="ghost"
                        size="xs"
                        :loading="readAll.processing"
                        @click="markAllRead"
                    />
                </div>

                <div v-if="failed" class="flex flex-col items-start gap-2 p-4 text-sm text-muted">
                    <p role="alert">Notifications couldn't be loaded.</p>
                    <UButton label="Try again" color="neutral" variant="outline" size="xs" @click="load" />
                </div>
                <div v-else-if="notifications === null" class="flex flex-col gap-3 p-4" aria-busy="true">
                    <span class="sr-only">Loading {{ plural(unread, 'unread notification') }}</span>
                    <USkeleton v-for="n in 3" :key="n" class="h-10 w-full" />
                </div>
                <p v-else-if="notifications.length === 0" class="p-4 text-sm text-muted">
                    No notifications yet. New leads, sequence replies, mailbox problems and finished imports show here.
                </p>
                <ul v-else class="max-h-96 divide-y divide-default overflow-y-auto">
                    <li v-for="notification in notifications" :key="notification.id">
                        <Link
                            :href="`/notifications/${notification.id}`"
                            class="flex gap-3 px-4 py-3 hover:bg-elevated focus-visible:bg-elevated focus-visible:outline-none"
                            @click="open = false"
                        >
                            <UIcon :name="icons[notification.kind]" class="mt-0.5 size-4 shrink-0 text-muted" />
                            <span class="min-w-0 flex-1">
                                <span
                                    class="block text-sm wrap-break-word"
                                    :class="notification.read_at ? 'text-muted' : 'font-medium text-highlighted'"
                                >
                                    {{ notification.title }}
                                </span>
                                <span
                                    v-if="notification.detail"
                                    class="line-clamp-2 text-xs wrap-break-word text-muted"
                                >
                                    {{ notification.detail }}
                                </span>
                                <time :datetime="notification.created_at" class="block text-xs text-muted tabular-nums">
                                    {{ formatDateTime(notification.created_at) }}
                                </time>
                            </span>
                            <span v-if="!notification.read_at" class="mt-1.5 size-2 shrink-0 rounded-full bg-primary">
                                <span class="sr-only">Unread</span>
                            </span>
                        </Link>
                    </li>
                </ul>
            </div>
        </template>
    </UPopover>
</template>
