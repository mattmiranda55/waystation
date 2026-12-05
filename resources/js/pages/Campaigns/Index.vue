<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import CampaignStatusBadge, { type CampaignStatus } from '@/components/CampaignStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import { formatDateTime, formatNumber, formatPercent } from '@/lib/format';
import type { Paginated } from '@/types';

interface Campaign {
    id: number;
    name: string;
    status: CampaignStatus;
    subject: string;
    audience: { type: 'list' | 'segment'; id: number; name: string };
    subscription_type: { id: number; name: string };
    recipients: number;
    open_rate: number | null;
    click_rate: number | null;
    scheduled_at: string | null;
    sent_at: string | null;
    updated_at: string;
    updated_by: { id: number; name: string };
}

type StatusFilter = 'all' | CampaignStatus;

const props = defineProps<{
    filters: { status: StatusFilter; search: string };
    counts: Record<StatusFilter, number>;
    campaigns: Paginated & { data: Campaign[] };
}>();

const status = ref(props.filters.status);
const search = ref(props.filters.search);
const page = ref(props.campaigns.page);
const sorting = ref([{ id: 'when', desc: true }]);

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

const rows = computed(() =>
    props.campaigns.data.filter((campaign) => status.value === 'all' || campaign.status === status.value),
);

const right = { class: { th: 'text-right', td: 'text-right' } };

const columns: TableColumn<Campaign>[] = [
    { accessorKey: 'name', header: 'Campaign' },
    { accessorKey: 'status', header: 'Status' },
    { id: 'audience', header: 'Audience' },
    { accessorKey: 'recipients', header: 'Recipients', meta: right },
    { accessorKey: 'open_rate', header: 'Opens', meta: right },
    { accessorKey: 'click_rate', header: 'Clicks', meta: right },
    { id: 'when', header: 'Sent or scheduled' },
];

function href(campaign: Campaign) {
    return campaign.status === 'draft' ? `/campaigns/${campaign.id}/edit` : `/campaigns/${campaign.id}`;
}

function when(campaign: Campaign) {
    if (campaign.sent_at) {
        return { label: 'Sent', at: campaign.sent_at };
    }
    if (campaign.scheduled_at) {
        return { label: campaign.status === 'sending' ? 'Started' : 'Scheduled', at: campaign.scheduled_at };
    }

    return { label: 'Edited', at: campaign.updated_at };
}

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([status, page, sorting], applyFilters, { deep: true });

function applyFilters() {
    const sort = sorting.value.map((rule) => (rule.desc ? `-${rule.id}` : rule.id)).join(',');
    const query = { status: status.value, search: search.value, page: page.value, sort };

    router.get('/campaigns', query, { preserveState: true, replace: true });
}
</script>

<template>
    <Head title="Campaigns" />

    <PageHeader title="Campaigns" description="Broadcast email sent through SES to a list or segment.">
        <template #actions>
            <UButton label="New campaign" icon="i-lucide-plus" to="/campaigns/32/edit" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="status" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name or subject"
                class="w-full sm:w-72"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="rows"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                empty="No campaigns match these filters."
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Campaign" /></template>
                <template #recipients-header="{ column }">
                    <SortHeader :column="column" label="Recipients" />
                </template>
                <template #open_rate-header="{ column }"><SortHeader :column="column" label="Opens" /></template>
                <template #click_rate-header="{ column }"><SortHeader :column="column" label="Clicks" /></template>

                <template #name-cell="{ row }">
                    <Link :href="href(row.original)" class="group block max-w-md">
                        <span class="block truncate font-medium text-highlighted group-hover:underline">
                            {{ row.original.name }}
                        </span>
                        <span class="block truncate text-xs text-muted">{{ row.original.subject }}</span>
                    </Link>
                </template>
                <template #status-cell="{ row }">
                    <CampaignStatusBadge :status="row.original.status" />
                </template>
                <template #audience-cell="{ row }">
                    <div class="flex items-center gap-1.5">
                        <UIcon
                            :name="row.original.audience.type === 'list' ? 'i-lucide-list' : 'i-lucide-filter'"
                            class="size-3.5 text-muted"
                        />
                        <span class="text-highlighted">{{ row.original.audience.name }}</span>
                    </div>
                    <div class="text-xs text-muted">{{ row.original.subscription_type.name }}</div>
                </template>
                <template #recipients-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.recipients) }}</span>
                </template>
                <template #open_rate-cell="{ row }">
                    <span v-if="row.original.open_rate !== null" class="tabular-nums">
                        {{ formatPercent(row.original.open_rate) }}
                    </span>
                    <span v-else class="text-dimmed">Not sent</span>
                </template>
                <template #click_rate-cell="{ row }">
                    <span v-if="row.original.click_rate !== null" class="tabular-nums">
                        {{ formatPercent(row.original.click_rate) }}
                    </span>
                    <span v-else class="text-dimmed">Not sent</span>
                </template>
                <template #when-cell="{ row }">
                    <div class="text-highlighted tabular-nums">{{ formatDateTime(when(row.original).at) }}</div>
                    <div class="text-xs text-muted">
                        {{ when(row.original).label }} by {{ row.original.updated_by.name }}
                    </div>
                </template>
            </UTable>
            <div class="flex items-center justify-between border-t border-default px-4 py-2.5 text-sm text-muted">
                <span>{{ formatNumber(campaigns.total) }} campaigns</span>
                <UPagination
                    v-model:page="page"
                    :total="campaigns.total"
                    :items-per-page="campaigns.per_page"
                    size="sm"
                />
            </div>
        </div>
    </section>
</template>
