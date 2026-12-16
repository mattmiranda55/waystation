<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';

import DripStatusBadge, { type DripStatus } from '@/components/DripStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import { formatDateTime, formatNumber } from '@/lib/format';
import { startTypes, type StartType } from '@/lib/drips';
import { useCanManageMarketing } from '@/lib/roles';

interface Drip {
    id: number;
    name: string;
    status: DripStatus;
    locked: boolean;
    start_type: StartType;
    list: { id: number; name: string } | null;
    emails: number;
    active: number;
    sent: number;
    updated_at: string;
    updated_by: { id: number; name: string } | null;
}

defineProps<{ drips: Drip[] }>();

const canManage = useCanManageMarketing();

const columns: TableColumn<Drip>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'list', header: 'List' },
    { accessorKey: 'start_type', header: 'Starts' },
    { accessorKey: 'emails', header: 'Emails', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'active', header: 'In progress', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'sent', header: 'Sent', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'updated_at', header: 'Updated' },
];

function newDrip() {
    router.post('/drip-campaigns');
}

function href(drip: Drip) {
    return drip.status === 'draft' && canManage.value
        ? `/drip-campaigns/${drip.id}/edit`
        : `/drip-campaigns/${drip.id}`;
}
</script>

<template>
    <Head title="Drip campaigns" />

    <PageHeader title="Drip campaigns">
        <template #actions>
            <UButton v-if="canManage" label="New drip campaign" icon="i-lucide-plus" @click="newDrip" />
        </template>
    </PageHeader>

    <div class="overflow-hidden rounded-md border border-default bg-default">
        <UTable :data="drips" :columns="columns">
            <template #name-cell="{ row }">
                <Link :href="href(row.original)" class="font-medium text-highlighted hover:underline">
                    {{ row.original.name }}
                </Link>
            </template>
            <template #status-cell="{ row }">
                <DripStatusBadge :status="row.original.status" :locked="row.original.locked" />
            </template>
            <template #list-cell="{ row }">
                <Link v-if="row.original.list" :href="`/lists/${row.original.list.id}`" class="hover:underline">
                    {{ row.original.list.name }}
                </Link>
                <span v-else class="text-muted">No list</span>
            </template>
            <template #start_type-cell="{ row }">
                <span class="text-muted">{{ startTypes[row.original.start_type].label }}</span>
            </template>
            <template #emails-cell="{ row }">
                <span class="tabular-nums">{{ formatNumber(row.original.emails) }}</span>
            </template>
            <template #active-cell="{ row }">
                <span class="tabular-nums">{{ formatNumber(row.original.active) }}</span>
            </template>
            <template #sent-cell="{ row }">
                <span class="tabular-nums">{{ formatNumber(row.original.sent) }}</span>
            </template>
            <template #updated_at-cell="{ row }">
                <div class="tabular-nums">{{ formatDateTime(row.original.updated_at) }}</div>
                <div v-if="row.original.updated_by" class="text-xs text-muted">{{ row.original.updated_by.name }}</div>
            </template>

            <template #empty>
                <div class="flex flex-col items-center gap-3 py-6">
                    <p class="text-sm text-muted">No drip campaigns yet. Start one from a static list.</p>
                    <UButton
                        v-if="canManage"
                        label="New drip campaign"
                        icon="i-lucide-plus"
                        size="sm"
                        @click="newDrip"
                    />
                </div>
            </template>
        </UTable>
    </div>
</template>
