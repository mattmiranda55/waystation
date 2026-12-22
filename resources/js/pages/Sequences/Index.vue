<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, formatPercent, plural, sequenceStatuses } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated, SequenceStatus } from '@/types';

interface Sequence {
    id: number;
    name: string;
    status: SequenceStatus;
    owner: { id: number; name: string };
    steps_count: number;
    active_enrollments: number;
    total_enrollments: number;
    can_edit: boolean;
    reply_rate: number | null;
    updated_at: string;
}

type StatusFilter = 'all' | SequenceStatus;

const props = defineProps<{
    filters: { status: StatusFilter; search: string; sort: string };
    counts: Record<StatusFilter, number>;
    sequences: Paginated & { data: Sequence[] };
}>();

const status = ref(props.filters.status);
const search = ref(props.filters.search);

const { page, perPage, sorting } = useServerTable({
    url: () => '/sequences',
    page: props.sequences.page,
    perPage: props.sequences.per_page,
    sort: props.filters.sort,
    filters: { status },
    search,
});

const statusLabels: Record<StatusFilter, string> = {
    all: 'All',
    active: 'Active',
    paused: 'Paused',
    draft: 'Drafts',
};

const tabs = computed(() =>
    (Object.keys(statusLabels) as StatusFilter[]).map((value) => ({
        value,
        label: statusLabels[value],
        badge: { label: String(props.counts[value]), color: 'neutral' as const, variant: 'subtle' as const },
    })),
);

const filtered = computed(() => status.value !== 'all' || search.value !== '');

const right = { class: { th: 'text-right', td: 'text-right' } };

const columns: TableColumn<Sequence>[] = [
    { accessorKey: 'name', header: 'Sequence' },
    { accessorKey: 'status', header: 'Status' },
    { id: 'owner', header: 'Created by' },
    { accessorKey: 'steps_count', header: 'Steps', meta: right },
    { accessorKey: 'active_enrollments', header: 'Active', meta: right },
    { accessorKey: 'reply_rate', header: 'Reply rate', meta: right },
    { accessorKey: 'updated_at', header: 'Last updated' },
    { id: 'actions' },
];

function href(sequence: Sequence) {
    return sequence.status === 'draft' ? `/sequences/${sequence.id}/edit` : `/sequences/${sequence.id}`;
}

const confirm = useConfirm();

async function destroy(sequence: Sequence) {
    const confirmed = await confirm({
        title: `Delete ${sequence.name}?`,
        description: "The sequence and its steps are removed. This can't be undone.",
        confirmLabel: 'Delete sequence',
    });
    if (confirmed) {
        router.delete(`/sequences/${sequence.id}`, { preserveScroll: true });
    }
}

function actions(sequence: Sequence): DropdownMenuItem[] {
    const items: DropdownMenuItem[] = [
        { label: 'Open', icon: 'i-lucide-route', to: href(sequence) },
        {
            label: 'Duplicate',
            icon: 'i-lucide-copy',
            onSelect: () => router.post(`/sequences/${sequence.id}/duplicate`),
        },
    ];
    if (sequence.can_edit && sequence.total_enrollments === 0) {
        items.push({ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => destroy(sequence) });
    }

    return items;
}

function clearFilters() {
    status.value = 'all';
    search.value = '';
}
</script>

<template>
    <Head title="Sequences" />

    <PageHeader title="Sequences" :description="plural(counts.all, 'sequence')">
        <template #actions>
            <UButton label="New sequence" icon="i-lucide-plus" @click="router.post('/sequences')" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="status" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search sequences…"
                aria-label="Search sequences"
                class="w-full sm:w-72"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="sequences.data"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Sequence" /></template>
                <template #active_enrollments-header="{ column }">
                    <SortHeader :column="column" label="Active" />
                </template>
                <template #reply_rate-header="{ column }"><SortHeader :column="column" label="Reply rate" /></template>
                <template #updated_at-header="{ column }">
                    <SortHeader :column="column" label="Last updated" />
                </template>

                <template #name-cell="{ row }">
                    <Link :href="href(row.original)" class="font-medium text-highlighted hover:underline">
                        {{ row.original.name }}
                    </Link>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="sequenceStatuses[row.original.status].tone">
                        {{ sequenceStatuses[row.original.status].label }}
                    </StatusBadge>
                </template>
                <template #owner-cell="{ row }">{{ row.original.owner.name }}</template>
                <template #steps_count-cell="{ row }">
                    <span class="tabular-nums">{{ row.original.steps_count }}</span>
                </template>
                <template #active_enrollments-cell="{ row }">
                    <span class="text-highlighted tabular-nums">{{
                        formatNumber(row.original.active_enrollments)
                    }}</span>
                    <span class="text-xs text-muted tabular-nums">
                        of {{ formatNumber(row.original.total_enrollments) }}</span
                    >
                </template>
                <template #reply_rate-cell="{ row }">
                    <span v-if="row.original.reply_rate !== null" class="tabular-nums">
                        {{ formatPercent(row.original.reply_rate) }}
                    </span>
                    <span v-else class="text-muted">No sends yet</span>
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.updated_at) }}</span>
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
                        <p class="text-sm text-muted">No sequences match these filters.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">
                            No sequences yet. Create one to start following up with contacts.
                        </p>
                        <UButton
                            label="New sequence"
                            icon="i-lucide-plus"
                            size="sm"
                            @click="router.post('/sequences')"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="sequences.total" />
        </div>
    </section>
</template>
