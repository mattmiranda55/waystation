<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, formatPercent, sequenceStatuses } from '@/lib/format';
import type { Paginated, SequenceStatus } from '@/types';

interface Sequence {
    id: number;
    name: string;
    status: SequenceStatus;
    owner: { id: number; name: string };
    steps_count: number;
    active_enrollments: number;
    total_enrollments: number;
    reply_rate: number | null;
    updated_at: string;
}

type StatusFilter = 'all' | SequenceStatus;

const props = defineProps<{
    filters: { status: StatusFilter; search: string };
    counts: Record<StatusFilter, number>;
    sequences: Paginated & { data: Sequence[] };
}>();

const status = ref(props.filters.status);
const search = ref(props.filters.search);
const page = ref(props.sequences.page);
const perPage = ref(props.sequences.per_page);
const sorting = ref([{ id: 'updated_at', desc: true }]);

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

const rows = computed(() =>
    props.sequences.data.filter((sequence) => status.value === 'all' || sequence.status === status.value),
);

const right = { class: { th: 'text-right', td: 'text-right' } };

const columns: TableColumn<Sequence>[] = [
    { accessorKey: 'name', header: 'Sequence' },
    { accessorKey: 'status', header: 'Status' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'steps_count', header: 'Steps', meta: right },
    { accessorKey: 'active_enrollments', header: 'Active', meta: right },
    { accessorKey: 'reply_rate', header: 'Reply rate', meta: right },
    { accessorKey: 'updated_at', header: 'Last updated' },
];

function href(sequence: Sequence) {
    return sequence.status === 'draft' ? `/sequences/${sequence.id}/edit` : `/sequences/${sequence.id}`;
}

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([status, page, perPage, sorting], applyFilters, { deep: true });

function applyFilters() {
    const sort = sorting.value.map((rule) => (rule.desc ? `-${rule.id}` : rule.id)).join(',');
    const query = { status: status.value, search: search.value, page: page.value, per_page: perPage.value, sort };

    router.get('/sequences', query, { preserveState: true, replace: true });
}
</script>

<template>
    <Head title="Sequences" />

    <PageHeader title="Sequences" :description="`${formatNumber(sequences.total)} sequences`">
        <template #actions>
            <UButton label="New sequence" icon="i-lucide-plus" to="/sequences/9/edit" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="status" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput v-model="search" icon="i-lucide-search" placeholder="Search sequences" class="w-full sm:w-72" />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="rows"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                empty="No sequences match these filters."
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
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
                    <span v-else class="text-dimmed">No sends yet</span>
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.updated_at) }}</span>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="sequences.total" />
        </div>
    </section>
</template>
