<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import CampaignStatusBadge, { type CampaignStatus } from '@/components/CampaignStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, formatPercent } from '@/lib/format';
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
    filters: { activity: ActivityFilter; search: string };
    recipients: Paginated & { data: Recipient[] };
}>();

const excludeMachine = ref(true);
const activity = ref(props.filters.activity);
const search = ref(props.filters.search);
const page = ref(props.recipients.page);

const opens = computed(() => (excludeMachine.value ? props.stats.unique_opens_human : props.stats.unique_opens));
const duration = computed(() =>
    Math.round((new Date(props.campaign.finished_at).getTime() - new Date(props.campaign.sent_at).getTime()) / 60000),
);

const bars = computed(() => {
    const series = props.timeline.map((point) => ({
        label: point.label,
        opens: excludeMachine.value ? point.opens_human : point.opens,
        clicks: point.clicks,
    }));
    const max = Math.max(...series.map((point) => point.opens));

    return series.map((point) => ({
        ...point,
        opensHeight: (point.opens / max) * 100,
        clicksHeight: (point.clicks / max) * 100,
    }));
});

const activityTabs: { value: ActivityFilter; label: string }[] = [
    { value: 'all', label: 'All' },
    { value: 'opened', label: 'Opened' },
    { value: 'clicked', label: 'Clicked' },
    { value: 'not_opened', label: 'Not opened' },
    { value: 'bounced', label: 'Bounced' },
    { value: 'unsubscribed', label: 'Unsubscribed' },
    { value: 'complained', label: 'Complained' },
];

const deliveryStatuses: Record<DeliveryStatus, { label: string; tone: Tone }> = {
    delivered: { label: 'Delivered', tone: 'ok' },
    bounced: { label: 'Bounced', tone: 'danger' },
    unsubscribed: { label: 'Unsubscribed', tone: 'neutral' },
    complained: { label: 'Spam complaint', tone: 'warn' },
};

const recipientColumns: TableColumn<Recipient>[] = [
    { id: 'contact', header: 'Contact' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'opened_at', header: 'First opened' },
    { accessorKey: 'clicks', header: 'Clicks', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'detail', header: 'Detail' },
];

const linkColumns: TableColumn<(typeof props.links)[number]>[] = [
    { accessorKey: 'url', header: 'Link' },
    { accessorKey: 'unique_clicks', header: 'Unique clicks', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'clicks', header: 'Total clicks', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { id: 'share', header: 'Share of clicks' },
];

const totalLinkClicks = computed(() => props.links.reduce((sum, link) => sum + link.clicks, 0));

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([activity, page], applyFilters);

function applyFilters() {
    const query = { activity: activity.value, search: search.value, page: page.value };

    router.get(`/campaigns/${props.campaign.id}`, query, { preserveState: true, preserveScroll: true, replace: true });
}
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
                >. Finished in {{ duration }} minutes.
            </p>
        </template>
        <template #actions>
            <UButton
                label="View template"
                icon="i-lucide-eye"
                color="neutral"
                variant="outline"
                :to="`/templates/${campaign.template.id}/edit`"
            />
            <UButton label="Duplicate" icon="i-lucide-copy" color="neutral" variant="outline" />
            <UButton label="Export recipients" icon="i-lucide-download" color="neutral" variant="outline" />
        </template>
    </PageHeader>

    <div class="flex items-center justify-end">
        <USwitch
            v-model="excludeMachine"
            label="Exclude likely machine opens"
            :ui="{ label: 'text-sm font-normal text-muted' }"
        />
    </div>

    <section class="grid grid-cols-2 gap-3 md:grid-cols-4 xl:grid-cols-7">
        <StatCard label="Sent" :value="formatNumber(stats.sent)" :hint="`${formatNumber(stats.skipped)} skipped`" />
        <StatCard
            label="Delivered"
            :value="formatNumber(stats.delivered)"
            :hint="formatPercent(stats.delivered / stats.sent)"
        />
        <StatCard
            label="Unique opens"
            :value="formatNumber(opens)"
            :hint="`${formatPercent(opens / stats.delivered)} of delivered`"
        />
        <StatCard
            label="Unique clicks"
            :value="formatNumber(stats.unique_clicks)"
            :hint="`${formatPercent(stats.unique_clicks / opens)} of opens`"
        />
        <StatCard
            label="Bounces"
            :value="formatNumber(stats.hard_bounces + stats.soft_bounces)"
            :hint="`${formatNumber(stats.hard_bounces)} hard, ${formatNumber(stats.soft_bounces)} soft`"
            swatch="bg-error"
        />
        <StatCard
            label="Unsubscribes"
            :value="formatNumber(stats.unsubscribes)"
            :hint="formatPercent(stats.unsubscribes / stats.delivered)"
            swatch="bg-neutral-500"
        />
        <StatCard
            label="Spam complaints"
            :value="formatNumber(stats.complaints)"
            :hint="formatPercent(stats.complaints / stats.delivered)"
            swatch="bg-warning"
        />
    </section>

    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <h2 class="font-semibold text-highlighted">Opens and clicks over time</h2>
                    <div class="flex items-center gap-4 text-xs text-muted">
                        <span class="inline-flex items-center gap-1.5">
                            <span class="size-2 rounded-sm bg-primary" />Opens
                        </span>
                        <span class="inline-flex items-center gap-1.5">
                            <span class="size-2 rounded-sm bg-secondary" />Clicks
                        </span>
                        <span>{{ timezone }}</span>
                    </div>
                </div>
            </template>
            <div class="flex h-56 items-end gap-2" role="img" aria-label="Opens and clicks by time">
                <div v-for="bar in bars" :key="bar.label" class="flex h-full min-w-0 flex-1 flex-col justify-end gap-2">
                    <div
                        class="flex flex-1 items-end justify-center gap-0.5"
                        :title="`${bar.opens} opens, ${bar.clicks} clicks`"
                    >
                        <span
                            class="w-1/2 max-w-4 rounded-t-sm bg-primary"
                            :style="{ height: `${bar.opensHeight}%` }"
                        />
                        <span
                            class="w-1/2 max-w-4 rounded-t-sm bg-secondary"
                            :style="{ height: `${bar.clicksHeight}%` }"
                        />
                    </div>
                    <span class="truncate text-center text-[10px] text-muted">{{ bar.label }}</span>
                </div>
            </div>
        </UCard>

        <UCard title="Campaign">
            <dl class="flex flex-col gap-3 text-sm">
                <div>
                    <dt class="text-xs text-muted">Subject</dt>
                    <dd class="text-highlighted">{{ campaign.subject }}</dd>
                </div>
                <div>
                    <dt class="text-xs text-muted">From</dt>
                    <dd class="font-mono text-[13px] break-all text-highlighted">{{ campaign.from }}</dd>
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

    <section class="flex flex-col gap-3">
        <h2 class="font-semibold text-highlighted">Top links</h2>
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="links"
                :columns="linkColumns"
                :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #url-cell="{ row }">
                    <span class="block max-w-md truncate font-mono text-[13px] text-highlighted">{{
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
                        <div class="h-1.5 w-32 overflow-hidden rounded-full bg-elevated">
                            <div
                                class="h-full rounded-full bg-primary"
                                :style="{ width: `${(row.original.clicks / totalLinkClicks) * 100}%` }"
                            />
                        </div>
                        <span class="text-xs text-muted tabular-nums">
                            {{ formatPercent(row.original.clicks / totalLinkClicks) }}
                        </span>
                    </div>
                </template>
            </UTable>
        </div>
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="font-semibold text-highlighted">Recipient activity</h2>
            <UInput v-model="search" icon="i-lucide-search" placeholder="Search email or name" class="w-full sm:w-64" />
        </div>
        <UTabs v-model="activity" :items="activityTabs" :content="false" variant="link" size="sm" />
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="recipients.data"
                :columns="recipientColumns"
                empty="No recipients match this filter."
                :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #contact-cell="{ row }">
                    <Link :href="`/contacts/${row.original.contact.id}`" class="group block">
                        <span class="block text-highlighted group-hover:underline">{{
                            row.original.contact.name
                        }}</span>
                        <span class="block font-mono text-xs text-muted">{{ row.original.email }}</span>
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
                        <UTooltip v-if="row.original.machine_open" text="Likely machine open">
                            <UBadge label="Machine" color="neutral" variant="outline" size="sm" />
                        </UTooltip>
                    </div>
                    <span v-else class="text-dimmed">Not opened</span>
                </template>
                <template #clicks-cell="{ row }">
                    <span class="tabular-nums" :class="!row.original.clicks && 'text-dimmed'">{{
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
            </UTable>
            <div class="flex items-center justify-between border-t border-default px-4 py-2.5 text-sm text-muted">
                <span>{{ formatNumber(recipients.total) }} recipients</span>
                <UPagination
                    v-model:page="page"
                    :total="recipients.total"
                    :items-per-page="recipients.per_page"
                    size="sm"
                />
            </div>
        </div>
    </section>
</template>
