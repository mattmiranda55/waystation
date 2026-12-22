<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { useTimeoutFn } from '@vueuse/core';
import { computed, ref, watch } from 'vue';

import StatusBadge from '@/components/StatusBadge.vue';
import { deliveryStatuses, type DeliveryStatus } from '@/lib/drips';
import { dripEnrollmentStatuses, formatDateTime } from '@/lib/format';
import type { DripEnrollmentStatus } from '@/types';

export interface PathEmail {
    delivery_id: number | null;
    position: number;
    subject: string;
    variant: 'matched' | 'default' | null;
    status: DeliveryStatus | 'upcoming' | 'skip';
    at: string | null;
    detail: string | null;
}

export interface DripPath {
    basis: 'enrolled' | 'ended' | 'joins_now' | 'starts_now' | 'closed';
    status: DripEnrollmentStatus | null;
    past: PathEmail[];
    upcoming: PathEmail[];
    waiting_for: string | null;
    group: number | null;
    starts_at: string | null;
    checked_at: string;
}

const props = defineProps<{
    options: { id: number; name: string; email: string }[] | undefined;
    path: DripPath | null | undefined;
    listName: string | undefined;
    dripId: number;
    dirty?: boolean;
}>();

const open = defineModel<boolean>('open', { required: true });

const contactId = ref<number | undefined>(undefined);
const search = ref('');
const loading = ref(false);

function loadOptions() {
    router.reload({ only: ['contactOptions'], data: { contact_search: search.value }, preserveUrl: true });
}

watch(open, (value) => {
    if (value && !props.options) {
        loadOptions();
    }
});

const { start: searchSoon } = useTimeoutFn(loadOptions, 250, { immediate: false });
watch(search, () => searchSoon());

function loadPath() {
    router.reload({
        only: ['path'],
        data: { preview_contact: contactId.value },
        preserveUrl: true,
        onStart: () => (loading.value = true),
        onFinish: () => (loading.value = false),
    });
}

// The picked contact stays listed when a new search replaces the options.
const picked = ref<{ id: number; name: string; email: string } | undefined>(undefined);

watch(contactId, (id) => {
    picked.value = props.options?.find((contact) => contact.id === id) || picked.value;
    if (id) {
        loadPath();
    }
});

const items = computed(() => {
    const options = props.options || [];
    const current = picked.value;
    const all = current && !options.some((contact) => contact.id === current.id) ? [current, ...options] : options;

    return all.map((contact) => ({ label: contact.name, description: contact.email, value: contact.id }));
});

const basis = computed(() => {
    const path = props.path;
    if (!path) {
        return '';
    }
    if (path.basis === 'joins_now') {
        return props.listName ? `If they joined ${props.listName} now` : 'If they joined the list now';
    }
    if (path.basis === 'starts_now') {
        return 'If the drip campaign started now';
    }
    if (path.basis === 'closed') {
        return 'Not in this drip campaign. It’s archived, so nobody new joins.';
    }

    return '';
});

const rows = computed(() => (props.path ? [...props.path.past, ...props.path.upcoming] : []));

function status(email: PathEmail) {
    if (email.status === 'upcoming') {
        return { label: 'Upcoming', tone: 'info' as const };
    }
    if (email.status === 'skip') {
        return { label: 'Will skip', tone: 'warn' as const };
    }

    return deliveryStatuses[email.status];
}
</script>

<template>
    <USlideover v-model:open="open" title="Preview a contact" :ui="{ body: 'flex flex-col gap-4' }">
        <template #body>
            <USelectMenu
                v-model="contactId"
                v-model:search-term="search"
                ignore-filter
                :items="items"
                value-key="value"
                placeholder="Search by name or email…"
                class="w-full"
            />

            <p v-if="dirty" class="text-sm text-muted">Save your changes to include them in the preview.</p>

            <div v-if="loading" class="flex justify-center py-6">
                <UIcon name="i-lucide-loader-circle" class="size-5 animate-spin text-muted" />
            </div>

            <template v-else-if="contactId && path">
                <div class="flex flex-wrap items-center gap-2 text-sm">
                    <StatusBadge v-if="path.status" :tone="dripEnrollmentStatuses[path.status].tone">
                        {{ dripEnrollmentStatuses[path.status].label }}
                    </StatusBadge>
                    <span v-if="basis" class="text-highlighted">{{ basis }}</span>
                    <UBadge
                        v-if="path.group !== null"
                        :label="`Group ${path.group}`"
                        color="neutral"
                        variant="subtle"
                    />
                    <span v-if="path.starts_at && path.basis !== 'enrolled'" class="text-muted">
                        Starts {{ formatDateTime(path.starts_at) }}
                    </span>
                </div>
                <p v-if="rows.length" class="text-xs text-muted">
                    Variants and skips as of {{ formatDateTime(path.checked_at) }}
                </p>

                <ol v-if="rows.length" class="flex flex-col divide-y divide-default rounded-md border border-default">
                    <li v-for="(email, index) in rows" :key="index" class="flex flex-col gap-1 px-3 py-2.5 text-sm">
                        <div class="flex items-start justify-between gap-3">
                            <span class="text-xs font-medium text-muted">
                                {{ email.position ? `Email ${email.position}` : 'Deleted email' }}
                            </span>
                            <StatusBadge :tone="status(email).tone">{{ status(email).label }}</StatusBadge>
                        </div>
                        <div class="flex items-center gap-2">
                            <UBadge
                                v-if="email.variant"
                                :label="email.variant === 'matched' ? 'Matches' : 'Default'"
                                :color="email.variant === 'matched' ? 'primary' : 'neutral'"
                                variant="subtle"
                                size="sm"
                            />
                            <a
                                v-if="email.delivery_id"
                                :href="`/drip-campaigns/${dripId}/deliveries/${email.delivery_id}`"
                                target="_blank"
                                rel="noopener"
                                class="min-w-0 truncate text-highlighted hover:underline"
                            >
                                {{ email.subject }}
                            </a>
                            <span v-else class="min-w-0 truncate text-highlighted">{{ email.subject }}</span>
                        </div>
                        <div v-if="email.at" class="text-xs text-muted tabular-nums">
                            {{ formatDateTime(email.at) }}
                        </div>
                        <div v-if="email.detail" class="text-xs text-muted">{{ email.detail }}</div>
                    </li>
                </ol>
                <p v-if="path.waiting_for" class="text-sm text-muted">
                    Nothing more until they have a {{ path.waiting_for }}.
                </p>
                <p v-else-if="!rows.length && path.basis !== 'closed'" class="text-sm text-muted">No emails.</p>
            </template>
        </template>
    </USlideover>
</template>
