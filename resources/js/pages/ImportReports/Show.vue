<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated, Tone } from '@/types';

type Status = 'running' | 'stalled' | 'completed' | 'completed_with_skips' | 'failed' | 'canceled';

interface Breakdown {
    type: string;
    created: number;
    updated: number;
    skipped: number;
}

interface Owner {
    source_email: string;
    user: { id: number; name: string } | null;
    contacts: number;
}

interface Skipped {
    id: number;
    record: string;
    type: string;
    source_id: string;
    reason: string;
    detail: string;
}

const props = defineProps<{
    report: {
        id: number;
        source: 'hubspot' | 'sendy' | 'csv';
        name: string;
        status: Status;
        started_by: { id: number; name: string } | null;
        started_at: string;
        finished_at: string | null;
        counts: { created: number; updated: number; skipped: number; suppressed: number };
        error: string | null;
    };
    breakdown: Breakdown[];
    owners: Owner[];
    reasons: { value: string; label: string; count: number }[];
    skipped: Paginated & { data: Skipped[] };
    filters: { reason: string };
}>();

const sources = { hubspot: 'HubSpot', sendy: 'Sendy', csv: 'CSV file' };
const statuses: Record<Status, { label: string; tone: Tone }> = {
    running: { label: 'Running', tone: 'info' },
    stalled: { label: 'Waiting for recovery', tone: 'warn' },
    completed: { label: 'Completed', tone: 'ok' },
    completed_with_skips: { label: 'Completed with skips', tone: 'warn' },
    failed: { label: 'Failed', tone: 'danger' },
    canceled: { label: 'Canceled', tone: 'neutral' },
};

const reason = ref(props.filters.reason);
const reasonItems = [
    { value: 'all', label: 'All reasons' },
    ...props.reasons.map((item) => ({ value: item.value, label: `${item.label} (${formatNumber(item.count)})` })),
];

const { page, perPage, getRowId } = useServerTable({
    url: () => `/settings/imports/${props.report.id}`,
    page: props.skipped.page,
    perPage: props.skipped.per_page,
    sort: '',
    filters: { reason },
});

const breakdownColumns: TableColumn<Breakdown>[] = [
    { accessorKey: 'type', header: 'Records' },
    { accessorKey: 'created', header: 'Created' },
    { accessorKey: 'updated', header: 'Updated' },
    { accessorKey: 'skipped', header: 'Skipped' },
];

const ownerColumns: TableColumn<Owner>[] = [
    { accessorKey: 'source_email', header: `${sources[props.report.source]} owner` },
    { accessorKey: 'user', header: 'Waystation user' },
    { accessorKey: 'contacts', header: 'Contacts' },
];

const skippedColumns: TableColumn<Skipped>[] = [
    { accessorKey: 'record', header: 'Record' },
    { accessorKey: 'type', header: 'Type' },
    { accessorKey: 'reason', header: 'Reason' },
    ...(props.report.source === 'csv'
        ? []
        : [{ accessorKey: 'source_id', header: `${sources[props.report.source]} ID` } as TableColumn<Skipped>]),
];

const summary = [
    sources[props.report.source],
    `started ${props.report.started_by ? `by ${props.report.started_by.name} ` : ''}on ${formatDateTime(props.report.started_at)}`,
    props.report.finished_at && `finished ${formatDateTime(props.report.finished_at)}`,
]
    .filter(Boolean)
    .join(', ');

const unmatched = props.owners.filter((owner) => owner.user === null);
</script>

<template>
    <Head :title="report.name" />

    <PageHeader :title="report.name" :back="{ href: '/settings/imports', label: 'Imports' }">
        <template #badges>
            <StatusBadge :tone="statuses[report.status].tone">{{ statuses[report.status].label }}</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">{{ summary }}</p>
        </template>
        <template #actions>
            <UButton
                v-if="report.counts.skipped"
                label="Download skipped records"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                :to="`/settings/imports/${report.id}/skipped.csv`"
                external
                download
            />
        </template>
    </PageHeader>

    <UAlert
        v-if="report.status === 'stalled'"
        color="warning"
        variant="subtle"
        title="No progress for 15 minutes"
        description="The scheduler retries from the last saved step. If this persists, check the scheduler and queue worker."
    />

    <UAlert
        v-if="report.error"
        color="error"
        variant="subtle"
        icon="i-lucide-circle-alert"
        title="The import stopped"
        :description="report.error"
    />

    <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard label="Created" :value="formatNumber(report.counts.created)" />
        <StatCard label="Updated" :value="formatNumber(report.counts.updated)" />
        <StatCard label="Skipped" :value="formatNumber(report.counts.skipped)" />
        <StatCard label="Added to suppression list" :value="formatNumber(report.counts.suppressed)" />
    </section>

    <UAlert
        v-if="unmatched.length"
        color="warning"
        variant="subtle"
        icon="i-lucide-user-x"
        :title="`${plural(unmatched.length, `${sources[report.source]} owner`)} without a Waystation user`"
        description="Their records were imported without an owner. Invite them, then assign the records."
        :actions="[{ label: 'Invite users', to: '/settings/users', color: 'neutral', variant: 'outline', size: 'xs' }]"
    />

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <UCard :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">By record type</h2>
            </template>
            <UTable :data="breakdown" :columns="breakdownColumns">
                <template #type-cell="{ row }">
                    <span class="font-medium text-highlighted">{{ row.original.type }}</span>
                </template>
                <template #created-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.created) }}</span>
                </template>
                <template #updated-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.updated) }}</span>
                </template>
                <template #skipped-cell="{ row }">
                    <span class="tabular-nums" :class="row.original.skipped ? 'text-warning' : 'text-muted'">
                        {{ formatNumber(row.original.skipped) }}
                    </span>
                </template>
            </UTable>
        </UCard>

        <UCard v-if="owners.length" :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Owners</h2>
            </template>
            <UTable :data="owners" :columns="ownerColumns">
                <template #source_email-cell="{ row }">
                    <span class="font-mono text-[13px]">{{ row.original.source_email }}</span>
                </template>
                <template #user-cell="{ row }">
                    <span v-if="row.original.user" class="text-highlighted">{{ row.original.user.name }}</span>
                    <StatusBadge v-else tone="warn">No user</StatusBadge>
                </template>
                <template #contacts-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.contacts) }}</span>
                </template>
            </UTable>
        </UCard>
    </div>

    <UCard v-if="report.counts.skipped" :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Skipped records</h2>
                <USelect v-model="reason" :items="reasonItems" aria-label="Filter by reason" class="w-full sm:w-64" />
            </div>
        </template>
        <UTable :data="skipped.data" :columns="skippedColumns" :get-row-id="getRowId">
            <template #record-cell="{ row }">
                <span class="font-medium text-highlighted">{{ row.original.record }}</span>
            </template>
            <template #reason-cell="{ row }">
                <div class="text-highlighted">{{ row.original.reason }}</div>
                <div v-if="row.original.detail" class="max-w-md truncate text-xs text-muted">
                    {{ row.original.detail }}
                </div>
            </template>
            <template #source_id-cell="{ row }">
                <span class="font-mono text-[13px] text-muted">{{ row.original.source_id }}</span>
            </template>
            <template #empty>
                <div class="flex flex-col items-center gap-3 text-sm text-muted">
                    <p>No skipped records match this reason.</p>
                    <UButton
                        label="Show all reasons"
                        color="neutral"
                        variant="outline"
                        size="sm"
                        @click="reason = 'all'"
                    />
                </div>
            </template>
        </UTable>
        <TablePagination v-model:page="page" v-model:per-page="perPage" :total="skipped.total" />
    </UCard>

    <p v-else class="text-sm text-muted">
        Nothing was skipped. <Link href="/contacts" class="text-primary hover:underline">View contacts</Link>
    </p>
</template>
