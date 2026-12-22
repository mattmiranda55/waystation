<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import BroadcastStatusBadge, { type BroadcastStatus } from '@/components/BroadcastStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import SortHeader from '@/components/SortHeader.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, formatPercent } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated } from '@/types';
import { useCanManageMarketing } from '@/lib/roles';

interface Broadcast {
    id: number;
    name: string;
    status: BroadcastStatus;
    subject: string;
    audience: { type: 'list' | 'segment'; id: number; name: string } | null;
    subscription_type: { id: number; name: string } | null;
    recipients: number;
    open_rate: number | null;
    click_rate: number | null;
    scheduled_at: string | null;
    sent_at: string | null;
    updated_at: string;
    updated_by: { id: number; name: string } | null;
}

type StatusFilter = 'all' | BroadcastStatus;

const canManage = useCanManageMarketing();
const props = defineProps<{
    filters: { status: StatusFilter; search: string; sort: string };
    counts: Record<StatusFilter, number>;
    broadcasts: Paginated & { data: Broadcast[] };
}>();

const status = ref(props.filters.status);
const search = ref(props.filters.search);

const { page, perPage, sorting } = useServerTable({
    url: () => '/broadcasts',
    page: props.broadcasts.page,
    perPage: props.broadcasts.per_page,
    sort: props.filters.sort,
    filters: { status },
    search,
});

const statusLabels: Record<StatusFilter, string> = {
    all: 'All',
    draft: 'Drafts',
    scheduled: 'Scheduled',
    sending: 'Sending',
    sent: 'Sent',
};

const tabs = computed(() =>
    (Object.keys(statusLabels) as StatusFilter[]).map((value) => ({
        value,
        label: statusLabels[value],
        badge: { label: String(props.counts[value]), color: 'neutral' as const, variant: 'subtle' as const },
    })),
);

function lastActivity(broadcast: Broadcast) {
    if (broadcast.sent_at) {
        return { label: 'Sent', at: broadcast.sent_at };
    }
    if (broadcast.scheduled_at) {
        return { label: broadcast.status === 'sending' ? 'Started' : 'Scheduled', at: broadcast.scheduled_at };
    }

    return { label: 'Edited', at: broadcast.updated_at };
}

const rows = computed(() =>
    props.broadcasts.data.map((broadcast) => ({ ...broadcast, activity: lastActivity(broadcast) })),
);

type Row = (typeof rows.value)[number];

const right = { class: { th: 'text-right', td: 'text-right' } };

const columns: TableColumn<Row>[] = [
    { accessorKey: 'name', header: 'Broadcast' },
    { accessorKey: 'status', header: 'Status' },
    { id: 'audience', header: 'Audience' },
    { accessorKey: 'recipients', header: 'Recipients', meta: right },
    { accessorKey: 'open_rate', header: 'Opens', meta: right },
    { accessorKey: 'click_rate', header: 'Clicks', meta: right },
    { id: 'when', header: 'Last activity' },
    ...(canManage.value ? [{ id: 'actions' }] : []),
];

const filtered = computed(() => status.value !== 'all' || search.value !== '');

function newBroadcast() {
    router.post('/broadcasts');
}

function href(broadcast: Broadcast) {
    return broadcast.status === 'draft' && canManage.value
        ? `/broadcasts/${broadcast.id}/edit`
        : `/broadcasts/${broadcast.id}`;
}

const confirm = useConfirm();

async function destroy(broadcast: Broadcast) {
    const confirmed = await confirm({
        title: `Delete ${broadcast.name}?`,
        description: "The draft is removed. This can't be undone.",
        confirmLabel: 'Delete draft',
    });
    if (confirmed) {
        router.delete(`/broadcasts/${broadcast.id}`, { preserveScroll: true });
    }
}

function actions(broadcast: Broadcast): DropdownMenuItem[] {
    const items: DropdownMenuItem[] = [
        { label: 'Open', icon: 'i-lucide-send', to: href(broadcast) },
        {
            label: 'Duplicate',
            icon: 'i-lucide-copy',
            onSelect: () => router.post(`/broadcasts/${broadcast.id}/duplicate`),
        },
    ];
    if (broadcast.status === 'draft') {
        items.push({ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => destroy(broadcast) });
    }

    return items;
}

function clearFilters() {
    status.value = 'all';
    search.value = '';
}
</script>

<template>
    <Head title="Broadcasts" />

    <PageHeader title="Broadcasts">
        <template #actions>
            <UButton v-if="canManage" label="New broadcast" icon="i-lucide-plus" @click="newBroadcast" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs
                v-model="status"
                :items="tabs"
                :content="false"
                variant="link"
                size="sm"
                class="max-w-full items-start overflow-x-auto [scrollbar-width:none]"
                :ui="{ list: 'w-max min-w-full' }"
            />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name or subject…"
                aria-label="Search broadcasts"
                class="w-full sm:w-72"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="rows"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Broadcast" /></template>
                <template #recipients-header="{ column }">
                    <SortHeader :column="column" label="Recipients" />
                </template>
                <template #open_rate-header="{ column }">
                    <SortHeader :column="column" label="Opened (% of recipients)" />
                </template>
                <template #click_rate-header="{ column }">
                    <SortHeader :column="column" label="Clicked (% of recipients)" />
                </template>
                <template #when-header="{ column }"><SortHeader :column="column" label="Last activity" /></template>

                <template #name-cell="{ row }">
                    <Link :href="href(row.original)" class="group block max-w-md">
                        <span class="block truncate font-medium text-highlighted group-hover:underline">
                            {{ row.original.name }}
                        </span>
                        <span class="block truncate text-xs text-muted">{{ row.original.subject }}</span>
                    </Link>
                </template>
                <template #status-cell="{ row }">
                    <BroadcastStatusBadge :status="row.original.status" />
                </template>
                <template #audience-cell="{ row }">
                    <div v-if="row.original.audience" class="flex items-center gap-1.5">
                        <UIcon
                            :name="row.original.audience.type === 'list' ? 'i-lucide-list' : 'i-lucide-filter'"
                            class="size-3.5 text-muted"
                        />
                        <span class="text-highlighted">{{ row.original.audience.name }}</span>
                    </div>
                    <div v-else class="text-muted">No audience yet</div>
                    <div v-if="row.original.subscription_type" class="text-xs text-muted">
                        {{ row.original.subscription_type.name }}
                    </div>
                </template>
                <template #recipients-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.recipients) }}</span>
                </template>
                <template #open_rate-cell="{ row }">
                    <span v-if="row.original.open_rate !== null" class="tabular-nums">
                        {{ formatPercent(row.original.open_rate) }}
                    </span>
                    <span v-else class="text-muted">Not sent</span>
                </template>
                <template #click_rate-cell="{ row }">
                    <span v-if="row.original.click_rate !== null" class="tabular-nums">
                        {{ formatPercent(row.original.click_rate) }}
                    </span>
                    <span v-else class="text-muted">Not sent</span>
                </template>
                <template #when-cell="{ row }">
                    <div class="text-highlighted tabular-nums">{{ formatDateTime(row.original.activity.at) }}</div>
                    <div class="text-xs text-muted">
                        {{ row.original.activity.label
                        }}<template v-if="row.original.updated_by"> by {{ row.original.updated_by.name }}</template>
                    </div>
                </template>

                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu :items="actions(row.original)" :content="{ align: 'end' }">
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Actions for ${row.original.name}`"
                            />
                        </UDropdownMenu>
                    </div>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No broadcasts match these filters.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No broadcasts yet. Create one to send to a list or segment.</p>
                        <UButton
                            v-if="canManage"
                            label="New broadcast"
                            icon="i-lucide-plus"
                            size="sm"
                            @click="newBroadcast"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="broadcasts.total" />
        </div>
    </section>
</template>
