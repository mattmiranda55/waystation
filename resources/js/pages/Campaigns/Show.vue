<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CampaignStatusBadge, { type CampaignStatus } from '@/components/CampaignStatusBadge.vue';
import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, formatPercent, plural, ratio } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated, Tone } from '@/types';

type DeliveryStatus = 'delivered' | 'bounced' | 'unsubscribed' | 'complained';
type ActivityFilter = 'all' | 'opened' | 'clicked' | 'not_opened' | 'bounced' | 'unsubscribed' | 'complained';

interface Recipient {
    id: number;
    contact: { id: number; name: string };
    email: string;
    status: DeliveryStatus;
    opened_at: string | null;
    machine_open: boolean;
    clicks: number;
    detail: string | null;
}

const props = defineProps<{
    campaign: {
        id: number;
        name: string;
        status: CampaignStatus;
        subject: string;
        from: string;
        audience: { type: 'list' | 'segment'; id: number; name: string };
        subscription_type: { id: number; name: string };
        template: { id: number; name: string };
        sent_at: string;
        finished_at: string;
        track_opens: boolean;
        track_clicks: boolean;
        sent_by: { id: number; name: string };
    };
    timezone: string;
    stats: {
        sent: number;
        delivered: number;
        skipped: number;
        unique_opens: number;
        unique_opens_human: number;
        unique_clicks: number;
        hard_bounces: number;
        soft_bounces: number;
        unsubscribes: number;
        complaints: number;
    };
    timeline: { label: string; opens: number; opens_human: number; clicks: number }[];
    links: { url: string; clicks: number; unique_clicks: number }[];
    filters: { activity: ActivityFilter; search: string; sort: string };
    activityCounts: Record<ActivityFilter, number>;
    recipients: Paginated & { data: Recipient[] };
    exportColumns: ExportColumn[];
}>();

const toast = useToast();

const excludeMachine = ref(true);
const activity = ref(props.filters.activity);
const search = ref(props.filters.search);

const { page, perPage, getRowId } = useServerTable({
    url: () => `/campaigns/${props.campaign.id}`,
    page: props.recipients.page,
    perPage: props.recipients.per_page,
    sort: props.filters.sort,
    filters: { activity },
    search,
});

const opens = computed(() => (excludeMachine.value ? props.stats.unique_opens_human : props.stats.unique_opens));
const duration = computed(() =>
    Math.round((new Date(props.campaign.finished_at).getTime() - new Date(props.campaign.sent_at).getTime()) / 60000),
);

function share(part: number, whole: number, suffix = '') {
    const value = ratio(part, whole);
    if (value === null) {
        return 'No data yet';
    }

    return `${formatPercent(value)}${suffix}`;
}

const series = computed(() =>
    props.timeline.map((point) => ({
        label: point.label,
        opens: excludeMachine.value ? point.opens_human : point.opens,
        clicks: point.clicks,
    })),
);

const chartCategories = [
    { key: 'opens' as const, label: 'Opens', color: 'primary' },
    { key: 'clicks' as const, label: 'Clicks', color: 'secondary' },
];

const activityLabels: Record<ActivityFilter, string> = {
    all: 'All',
    opened: 'Opened',
    clicked: 'Clicked',
    not_opened: 'Not opened',
    bounced: 'Bounced',
    unsubscribed: 'Unsubscribed',
    complained: 'Complained',
};

const activityTabs = computed(() =>
    (Object.keys(activityLabels) as ActivityFilter[]).map((value) => ({
        value,
        label: activityLabels[value],
        badge: {
            label: formatNumber(props.activityCounts[value]),
            color: 'neutral' as const,
            variant: 'subtle' as const,
        },
    })),
);

const deliveryStatuses: Record<DeliveryStatus, { label: string; tone: Tone }> = {
    delivered: { label: 'Delivered', tone: 'ok' },
    bounced: { label: 'Bounced', tone: 'danger' },
    unsubscribed: { label: 'Unsubscribed', tone: 'neutral' },
    complained: { label: 'Spam complaint', tone: 'warn' },
};

const right = { class: { th: 'text-right', td: 'text-right' } };

const recipientColumns: TableColumn<Recipient>[] = [
    { id: 'contact', header: 'Contact' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'opened_at', header: 'First opened' },
    { accessorKey: 'clicks', header: 'Clicks', meta: right },
    { accessorKey: 'detail', header: 'Detail' },
];

const linkColumns: TableColumn<(typeof props.links)[number]>[] = [
    { accessorKey: 'url', header: 'Link' },
    { accessorKey: 'unique_clicks', header: 'Unique clicks', meta: right },
    { accessorKey: 'clicks', header: 'Total clicks', meta: right },
    { id: 'share', header: 'Share of clicks' },
];

const totalLinkClicks = computed(() => props.links.reduce((sum, link) => sum + link.clicks, 0));

function linkShare(clicks: number) {
    const value = ratio(clicks, totalLinkClicks.value);

    return value === null ? 0 : value;
}

const filtered = computed(() => activity.value !== 'all' || search.value !== '');

function clearFilters() {
    activity.value = 'all';
    search.value = '';
}

function duplicate() {
    toast.add({ title: 'Campaign duplicated', description: `"${props.campaign.name} (copy)" is saved as a draft.` });
}

const exportOpen = ref(false);
</script>

<template>
    <Head :title="campaign.name" />

    <PageHeader :title="campaign.name" :back="{ href: '/campaigns', label: 'Campaigns' }">
        <template #badges>
            <CampaignStatusBadge :status="campaign.status" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Sent {{ formatDateTime(campaign.sent_at) }} by {{ campaign.sent_by.name }} to
                <Link :href="`/lists/${campaign.audience.id}`" class="text-primary hover:underline">{{
                    campaign.audience.name
                }}</Link
                >. Finished in {{ plural(duration, 'minute') }}.
            </p>
        </template>
        <template #actions>
            <UButton
                label="Edit template"
                icon="i-lucide-file-code-2"
                color="neutral"
                variant="outline"
                :to="`/templates/${campaign.template.id}/edit`"
            />
            <UButton label="Duplicate" icon="i-lucide-copy" color="neutral" variant="outline" @click="duplicate" />
            <UButton
                label="Export recipients"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
        </template>
    </PageHeader>

    <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard
            label="Unique opens"
            :value="formatNumber(opens)"
            :hint="share(opens, stats.delivered, ' of delivered')"
        />
        <StatCard
            label="Unique clicks"
            :value="formatNumber(stats.unique_clicks)"
            :hint="share(stats.unique_clicks, opens, ' of opens')"
        />
        <StatCard
            label="Delivered"
            :value="formatNumber(stats.delivered)"
            :hint="share(stats.delivered, stats.sent, ' of sent')"
        />
        <StatCard label="Sent" :value="formatNumber(stats.sent)" :hint="`${formatNumber(stats.skipped)} skipped`" />
    </section>

    <section
        class="-mt-3 flex flex-wrap gap-x-8 gap-y-2 rounded-md border border-default bg-default px-4 py-2.5 text-sm"
        aria-label="Delivery problems"
    >
        <div class="flex items-center gap-2">
            <span class="size-2 rounded-sm bg-error" aria-hidden="true" />
            <span class="text-muted">Bounces</span>
            <span class="font-medium text-highlighted tabular-nums">
                {{ formatNumber(stats.hard_bounces + stats.soft_bounces) }}
            </span>
            <span class="text-xs text-muted">
                {{ formatNumber(stats.hard_bounces) }} hard, {{ formatNumber(stats.soft_bounces) }} soft
            </span>
        </div>
        <div class="flex items-center gap-2">
            <span class="size-2 rounded-sm bg-inverted/40" aria-hidden="true" />
            <span class="text-muted">Unsubscribes</span>
            <span class="font-medium text-highlighted tabular-nums">{{ formatNumber(stats.unsubscribes) }}</span>
            <span class="text-xs text-muted">{{ share(stats.unsubscribes, stats.delivered) }}</span>
        </div>
        <div class="flex items-center gap-2">
            <span class="size-2 rounded-sm bg-warning" aria-hidden="true" />
            <span class="text-muted">Spam complaints</span>
            <span class="font-medium text-highlighted tabular-nums">{{ formatNumber(stats.complaints) }}</span>
            <span class="text-xs text-muted">{{ share(stats.complaints, stats.delivered) }}</span>
        </div>
    </section>

    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-3">
                    <div>
                        <h2 class="text-sm font-semibold text-highlighted">Opens and clicks over time</h2>
                        <p class="text-xs text-muted">{{ timezone }}</p>
                    </div>
                    <USwitch
                        v-model="excludeMachine"
                        label="Exclude likely machine opens"
                        :ui="{ label: 'text-sm font-normal text-muted' }"
                    />
                </div>
            </template>
            <UChart
                type="bar"
                :data="series"
                index="label"
                :categories="chartCategories"
                :height="224"
                :format="formatNumber"
                aria-label="Opens and clicks over time"
                :aria-description="`Opens and clicks per period in ${timezone}${excludeMachine ? ', likely machine opens excluded' : ''}.`"
            />
        </UCard>

        <UCard>
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Campaign</h2>
            </template>
            <dl class="flex flex-col gap-3 text-sm">
                <div>
                    <dt class="text-xs text-muted">Subject</dt>
                    <dd class="text-highlighted">{{ campaign.subject }}</dd>
                </div>
                <div>
                    <dt class="text-xs text-muted">From</dt>
                    <dd class="font-mono text-xs break-all text-highlighted">{{ campaign.from }}</dd>
                </div>
                <div>
                    <dt class="text-xs text-muted">Sent under</dt>
                    <dd class="text-highlighted">{{ campaign.subscription_type.name }}</dd>
                </div>
                <div>
                    <dt class="text-xs text-muted">Template</dt>
                    <dd>
                        <Link :href="`/templates/${campaign.template.id}/edit`" class="text-primary hover:underline">
                            {{ campaign.template.name }}
                        </Link>
                    </dd>
                </div>
                <div>
                    <dt class="text-xs text-muted">Tracking</dt>
                    <dd class="text-highlighted">
                        Opens {{ campaign.track_opens ? 'on' : 'off' }}, clicks
                        {{ campaign.track_clicks ? 'on' : 'off' }}
                    </dd>
                </div>
            </dl>
        </UCard>
    </div>

    <section v-if="campaign.track_clicks" class="flex flex-col gap-3">
        <h2 class="font-semibold text-highlighted">Top links</h2>
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="links" :columns="linkColumns" empty="No link clicks yet.">
                <template #url-cell="{ row }">
                    <span class="block max-w-md truncate font-mono text-xs text-highlighted" translate="no">{{
                        row.original.url
                    }}</span>
                </template>
                <template #unique_clicks-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.unique_clicks) }}</span>
                </template>
                <template #clicks-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.clicks) }}</span>
                </template>
                <template #share-cell="{ row }">
                    <div class="flex items-center gap-2">
                        <div class="h-1.5 w-32 overflow-hidden rounded-full bg-elevated" aria-hidden="true">
                            <div
                                class="h-full rounded-full bg-primary"
                                :style="{ width: `${linkShare(row.original.clicks) * 100}%` }"
                            />
                        </div>
                        <span class="text-xs text-muted tabular-nums">
                            {{ formatPercent(linkShare(row.original.clicks)) }}
                        </span>
                    </div>
                </template>
            </UTable>
        </div>
    </section>
    <p v-else class="text-sm text-muted">Click tracking was off for this campaign, so there is no link report.</p>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="font-semibold text-highlighted">Recipient activity</h2>
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search email or name…"
                aria-label="Search recipients"
                class="w-full sm:w-64"
            />
        </div>
        <UTabs v-model="activity" :items="activityTabs" :content="false" variant="link" size="sm" />
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="recipients.data" :columns="recipientColumns" :get-row-id="getRowId">
                <template #contact-cell="{ row }">
                    <Link :href="`/contacts/${row.original.contact.id}`" class="group block">
                        <span class="block text-highlighted group-hover:underline">{{
                            row.original.contact.name
                        }}</span>
                        <span class="block font-mono text-xs text-muted" translate="no">{{ row.original.email }}</span>
                    </Link>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="deliveryStatuses[row.original.status].tone">
                        {{ deliveryStatuses[row.original.status].label }}
                    </StatusBadge>
                </template>
                <template #opened_at-cell="{ row }">
                    <div v-if="row.original.opened_at" class="flex items-center gap-2">
                        <span class="tabular-nums">{{ formatDateTime(row.original.opened_at) }}</span>
                        <UBadge
                            v-if="row.original.machine_open"
                            label="Likely machine"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                    </div>
                    <span v-else class="text-muted">Not opened</span>
                </template>
                <template #clicks-cell="{ row }">
                    <span class="tabular-nums" :class="!row.original.clicks && 'text-muted'">{{
                        row.original.clicks
                    }}</span>
                </template>
                <template #detail-cell="{ row }">
                    <span
                        v-if="row.original.detail"
                        class="block max-w-72 truncate text-muted"
                        :title="row.original.detail"
                    >
                        {{ row.original.detail }}
                    </span>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No recipients match this filter.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <p v-else class="text-sm text-muted">No recipients yet.</p>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="recipients.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        singular="recipient"
        :count="recipients.total"
        :filtered="filtered"
        :columns="exportColumns"
    />
</template>
