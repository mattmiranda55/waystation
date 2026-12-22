<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import BroadcastStatusBadge, { type BroadcastStatus } from '@/components/BroadcastStatusBadge.vue';
import type { Visualization } from '@/components/DashboardWidget.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatNumber, formatPercent, lifecycleStages, plural, ratio } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';
import type { LifecycleStage } from '@/types';

type Range = '30d' | '90d' | '12m';
type Source = 'all' | 'broadcasts' | 'drips';

interface BroadcastRow {
    id: number;
    name: string;
    status: BroadcastStatus;
    sent_at: string;
    sent: number;
    open_rate: number;
    click_rate: number;
    bounces: number;
    unsubscribes: number;
}

interface ListRow {
    id: number;
    kind: 'list' | 'segment';
    name: string;
    start: number;
    end: number;
    joined: number;
    left: number;
}

interface Rep {
    id: number;
    name: string;
    team_id: number;
    emails_sent: number;
    replies: number;
    tasks_completed: number;
    leads_worked: number;
}

interface Stage {
    stage: LifecycleStage;
    entered: number;
    converted: number | null;
    median_days: number | null;
}

interface RepRow {
    key: string;
    team: boolean;
    name: string;
    note: string;
    emails_sent: number;
    replies: number;
    tasks_completed: number;
    leads_worked: number;
}

const props = defineProps<{
    filters: { range: Range; source: Source };
    timezone: string;
    dashboards: { id: number; name: string; widgets_count: number }[];
    email: {
        totals: {
            sent: number;
            delivered: number;
            unique_opens: number;
            unique_opens_human: number;
            unique_clicks: number;
            bounces: number;
            unsubscribes: number;
            complaints: number;
        };
        daily: {
            label: string;
            sent: number;
            opens: number;
            opens_human: number;
            clicks: number;
            bounces: number;
            unsubscribes: number;
            complaints: number;
        }[];
        broadcasts: BroadcastRow[];
    };
    audience: {
        totals: { contacts: number; added: number; removed: number; joined: number; left: number };
        contacts: { label: string; contacts: number }[];
        list_growth: { categories: { key: string; label: string }[]; rows: Record<string, string | number>[] };
        lists: ListRow[];
    };
    reps: {
        teams: { id: number; name: string; manager: { id: number; name: string } | null }[];
        reps: Rep[];
    };
    funnel: { stages: Stage[]; lead_to_customer_days: number | null; new_leads: number; leads_won_over: number };
}>();

const rangeItems = [
    { value: '30d', label: 'Last 30 days' },
    { value: '90d', label: 'Last 90 days' },
    { value: '12m', label: 'Last 12 months' },
];
const rangeLabels: Record<Range, string> = { '30d': 'last 30 days', '90d': 'last 90 days', '12m': 'last 12 months' };
const bucketLabels: Record<Range, string> = { '30d': 'Daily', '90d': 'Weekly', '12m': 'Monthly' };

const sourceItems = [
    { value: 'all', label: 'Broadcasts and drips' },
    { value: 'broadcasts', label: 'Broadcasts' },
    { value: 'drips', label: 'Drip campaigns' },
];
const sourceLabels: Record<Source, string> = {
    all: 'broadcasts and drip campaigns',
    broadcasts: 'broadcasts',
    drips: 'drip campaigns',
};

const range = ref(props.filters.range);
const source = ref(props.filters.source);
watch([range, source], ([rangeValue, sourceValue]) => {
    router.get(
        '/analytics',
        { range: rangeValue, source: sourceValue },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});

const tab = ref('email');
const tabs = [
    { label: 'Email', value: 'email', icon: 'i-lucide-mail' },
    { label: 'Audience', value: 'audience', icon: 'i-lucide-users' },
    { label: 'Rep activity', value: 'reps', icon: 'i-lucide-route' },
    { label: 'Lifecycle funnel', value: 'funnel', icon: 'i-lucide-filter' },
];

const right = { class: { th: 'text-right', td: 'text-right tabular-nums' } };

function share(part: number, whole: number, suffix = '') {
    const value = ratio(part, whole);
    if (value === null) {
        return 'No data yet';
    }

    return `${formatPercent(value)}${suffix}`;
}

function signed(value: number) {
    return value > 0 ? `+${formatNumber(value)}` : formatNumber(value);
}

const excludeMachine = ref(true);
const opens = computed(() =>
    excludeMachine.value ? props.email.totals.unique_opens_human : props.email.totals.unique_opens,
);

const engagementSeries = computed(() =>
    props.email.daily.map((day) => ({
        label: day.label,
        sent: day.sent,
        opens: excludeMachine.value ? day.opens_human : day.opens,
        clicks: day.clicks,
    })),
);
const engagementCategories = [
    { key: 'sent' as const, label: 'Sent' },
    { key: 'opens' as const, label: 'Opens' },
    { key: 'clicks' as const, label: 'Clicks' },
];
const problemCategories = [
    { key: 'bounces' as const, label: 'Bounces', color: 'error' },
    { key: 'unsubscribes' as const, label: 'Unsubscribes', color: 'neutral' },
    { key: 'complaints' as const, label: 'Spam complaints', color: 'warning' },
];

const broadcastColumns: TableColumn<BroadcastRow>[] = [
    { accessorKey: 'name', header: 'Broadcast' },
    { accessorKey: 'sent_at', header: 'Sent on' },
    { accessorKey: 'sent', header: 'Sent', meta: right },
    { accessorKey: 'open_rate', header: 'Open rate', meta: right },
    { accessorKey: 'click_rate', header: 'Click rate', meta: right },
    { accessorKey: 'bounces', header: 'Bounces', meta: right },
    { accessorKey: 'unsubscribes', header: 'Unsubscribes', meta: right },
];

const contactCategories = [{ key: 'contacts' as const, label: 'Contacts' }];

const listColumns: TableColumn<ListRow>[] = [
    { accessorKey: 'name', header: 'List or segment' },
    { accessorKey: 'start', header: 'Start', meta: right },
    { accessorKey: 'end', header: 'Now', meta: right },
    { accessorKey: 'joined', header: 'Joined', meta: right },
    { accessorKey: 'left', header: 'Left', meta: right },
    { id: 'net', header: 'Net change', meta: right },
];

const canManage = useCanManageMarketing();

function listHref(list: ListRow) {
    return list.kind === 'list' ? `/lists/${list.id}` : `/segments/${list.id}/edit`;
}

const team = ref('all');
const teamItems = computed(() => [
    { value: 'all', label: 'All teams' },
    ...props.reps.teams.map((item) => ({ value: String(item.id), label: item.name })),
]);

const visibleTeams = computed(() =>
    team.value === 'all' ? props.reps.teams : props.reps.teams.filter((item) => String(item.id) === team.value),
);
const visibleReps = computed(() =>
    props.reps.reps.filter((rep) => visibleTeams.value.some((item) => item.id === rep.team_id)),
);

function sum(reps: Rep[], key: 'emails_sent' | 'replies' | 'tasks_completed' | 'leads_worked') {
    return reps.reduce((total, rep) => total + rep[key], 0);
}

const repTotals = computed(() => ({
    emails_sent: sum(visibleReps.value, 'emails_sent'),
    replies: sum(visibleReps.value, 'replies'),
    tasks_completed: sum(visibleReps.value, 'tasks_completed'),
    leads_worked: sum(visibleReps.value, 'leads_worked'),
}));

const repSeries = computed(() =>
    visibleReps.value.map((rep) => ({ name: rep.name, emails_sent: rep.emails_sent, replies: rep.replies })),
);
const repCategories = [
    { key: 'emails_sent' as const, label: 'Sequence emails' },
    { key: 'replies' as const, label: 'Replies' },
];

const repRows = computed(() =>
    visibleTeams.value.flatMap((item) => {
        const members = props.reps.reps
            .filter((rep) => rep.team_id === item.id)
            .sort((a, b) => Number(b.id === item.manager?.id) - Number(a.id === item.manager?.id));
        const total: RepRow = {
            key: `team-${item.id}`,
            team: true,
            name: item.name,
            note: item.manager ? `Managed by ${item.manager.name}` : '',
            emails_sent: sum(members, 'emails_sent'),
            replies: sum(members, 'replies'),
            tasks_completed: sum(members, 'tasks_completed'),
            leads_worked: sum(members, 'leads_worked'),
        };

        return [
            total,
            ...members.map((rep): RepRow => ({
                key: `rep-${rep.id}`,
                team: false,
                name: rep.name,
                note: rep.id === item.manager?.id ? 'Manager' : '',
                emails_sent: rep.emails_sent,
                replies: rep.replies,
                tasks_completed: rep.tasks_completed,
                leads_worked: rep.leads_worked,
            })),
        ];
    }),
);

const repColumns: TableColumn<RepRow>[] = [
    { accessorKey: 'name', header: 'Team or rep' },
    { accessorKey: 'emails_sent', header: 'Sequence emails', meta: right },
    { accessorKey: 'replies', header: 'Replies', meta: right },
    { id: 'reply_rate', header: 'Reply rate', meta: right },
    { accessorKey: 'tasks_completed', header: 'Tasks completed', meta: right },
    { accessorKey: 'leads_worked', header: 'Leads worked', meta: right },
];

const repTableMeta = { class: { tr: (row: { original: RepRow }) => (row.original.team ? 'bg-elevated/50' : '') } };

const stageCount = (stage: LifecycleStage) => props.funnel.stages.find((item) => item.stage === stage);
const customers = computed(() => stageCount('customer'));

function nextStage(index: number) {
    return lifecycleStages[props.funnel.stages[index + 1].stage].label;
}

function funnelWidth(entered: number) {
    return `${Math.max((entered / Math.max(...props.funnel.stages.map((stage) => stage.entered), 1)) * 100, 1)}%`;
}

const stageColumns: TableColumn<Stage>[] = [
    { accessorKey: 'stage', header: 'Stage' },
    { accessorKey: 'entered', header: 'Entered', meta: right },
    { accessorKey: 'converted', header: 'Moved to next stage', meta: right },
    { id: 'conversion', header: 'Conversion', meta: right },
    { accessorKey: 'median_days', header: 'Median time in stage', meta: right },
];

const addTarget = ref<{ metric: string; visualization: Visualization; title: string } | null>(null);
const addOpen = ref(false);
const chosenDashboard = ref('');

const dashboardItems = computed(() =>
    props.dashboards.map((dashboard) => ({
        value: String(dashboard.id),
        label: dashboard.name,
        description: plural(dashboard.widgets_count, 'widget'),
    })),
);

function addToDashboard(metric: string, visualization: Visualization, title: string) {
    addTarget.value = { metric, visualization, title };
    chosenDashboard.value = dashboardItems.value.length ? dashboardItems.value[0].value : '';
    addOpen.value = true;
}

const adding = ref(false);

function confirmAdd() {
    if (!chosenDashboard.value || !addTarget.value) {
        return;
    }
    router.post(
        `/dashboards/${chosenDashboard.value}/widgets`,
        { metric: addTarget.value.metric, visualization: addTarget.value.visualization },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (adding.value = true),
            onSuccess: () => (addOpen.value = false),
            onFinish: () => (adding.value = false),
        },
    );
}
</script>

<template>
    <Head title="Analytics" />

    <PageHeader title="Analytics">
        <template #actions>
            <USelect
                v-model="range"
                :items="rangeItems"
                value-key="value"
                icon="i-lucide-calendar"
                aria-label="Date range"
                class="w-44"
            />
        </template>
    </PageHeader>

    <UTabs v-model="tab" :items="tabs" :content="false" variant="link" size="sm" class="-mt-2" />

    <template v-if="tab === 'email'">
        <USelect
            v-model="source"
            :items="sourceItems"
            value-key="value"
            icon="i-lucide-mail"
            aria-label="Emails to count"
            class="w-full sm:w-56"
        />

        <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <StatCard
                label="Sent"
                :value="formatNumber(email.totals.sent)"
                :hint="share(email.totals.delivered, email.totals.sent, ' delivered')"
            />
            <StatCard
                label="Unique opens"
                :value="formatNumber(opens)"
                :hint="share(opens, email.totals.delivered, ' of delivered')"
            />
            <StatCard
                label="Unique clicks"
                :value="formatNumber(email.totals.unique_clicks)"
                :hint="share(email.totals.unique_clicks, email.totals.delivered, ' of delivered')"
            />
            <StatCard
                label="Unsubscribes"
                :value="formatNumber(email.totals.unsubscribes)"
                :hint="share(email.totals.unsubscribes, email.totals.delivered, ' of delivered')"
            />
        </section>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <div>
                        <h2 class="text-sm font-semibold text-highlighted">Sends, opens and clicks</h2>
                        <p class="text-xs text-muted">{{ timezone }}</p>
                    </div>
                    <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
                        <USwitch
                            v-model="excludeMachine"
                            label="Exclude likely machine opens"
                            :ui="{ label: 'text-sm font-normal text-muted' }"
                        />
                        <UButton
                            label="Add to dashboard"
                            icon="i-lucide-layout-dashboard"
                            color="neutral"
                            variant="ghost"
                            size="sm"
                            @click="addToDashboard('email_engagement', 'line', 'Sends, opens and clicks')"
                        />
                    </div>
                </div>
            </template>
            <UChart
                type="line"
                :data="engagementSeries"
                index="label"
                :categories="engagementCategories"
                :height="240"
                :format="formatNumber"
                aria-label="Sends, opens and clicks over time"
                :aria-description="`${bucketLabels[range]} emails sent, unique opens and unique clicks across ${sourceLabels[source]} for the ${rangeLabels[range]}, in ${timezone}${excludeMachine ? ', likely machine opens excluded' : ''}.`"
            />
        </UCard>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Bounces and unsubscribes</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('email_problems', 'bar', 'Bounces and unsubscribes')"
                    />
                </div>
            </template>
            <UChart
                type="bar"
                stacked
                :data="email.daily"
                index="label"
                :categories="problemCategories"
                :height="200"
                :format="formatNumber"
                aria-label="Bounces and unsubscribes over time"
                :aria-description="`${bucketLabels[range]} bounces, unsubscribes and spam complaints across ${sourceLabels[source]} for the ${rangeLabels[range]}. ${formatNumber(email.totals.bounces)} bounces, ${formatNumber(email.totals.unsubscribes)} unsubscribes and ${formatNumber(email.totals.complaints)} spam complaints in total.`"
            />
        </UCard>

        <UCard v-if="source !== 'drips'" :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Broadcasts</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('broadcast_performance', 'table', 'Broadcasts')"
                    />
                </div>
            </template>
            <UTable :data="email.broadcasts" :columns="broadcastColumns" :ui="{ td: 'py-2.5' }">
                <template #name-cell="{ row }">
                    <span class="flex items-center gap-2">
                        <Link
                            :href="`/broadcasts/${row.original.id}`"
                            class="font-medium text-highlighted hover:underline"
                        >
                            {{ row.original.name }}
                        </Link>
                        <BroadcastStatusBadge v-if="row.original.status === 'sending'" :status="row.original.status" />
                    </span>
                </template>
                <template #sent_at-cell="{ row }">
                    <time :datetime="row.original.sent_at" class="text-muted tabular-nums">
                        {{ formatDate(row.original.sent_at) }}
                    </time>
                </template>
                <template #sent-cell="{ row }">{{ formatNumber(row.original.sent) }}</template>
                <template #open_rate-cell="{ row }">{{ formatPercent(row.original.open_rate) }}</template>
                <template #click_rate-cell="{ row }">{{ formatPercent(row.original.click_rate) }}</template>
                <template #bounces-cell="{ row }">{{ formatNumber(row.original.bounces) }}</template>
                <template #unsubscribes-cell="{ row }">{{ formatNumber(row.original.unsubscribes) }}</template>
                <template #empty>
                    <p class="text-sm text-muted">No broadcasts were sent in this period. Pick a longer date range.</p>
                </template>
            </UTable>
        </UCard>
    </template>

    <template v-else-if="tab === 'audience'">
        <section class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <StatCard
                label="Contacts"
                :value="formatNumber(audience.totals.contacts)"
                :hint="`${signed(audience.totals.added - audience.totals.removed)} in this period`"
            />
            <StatCard
                label="Contacts added"
                :value="formatNumber(audience.totals.added)"
                :hint="`${formatNumber(audience.totals.removed)} deleted`"
            />
            <StatCard
                label="List and segment joins"
                :value="formatNumber(audience.totals.joined)"
                :hint="`${formatNumber(audience.totals.left)} left`"
            />
        </section>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Contacts over time</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('contacts_total', 'area', 'Contacts over time')"
                    />
                </div>
            </template>
            <UChart
                type="area"
                :data="audience.contacts"
                index="label"
                :categories="contactCategories"
                :height="200"
                :format="formatNumber"
                aria-label="Contacts over time"
                :aria-description="`Total contacts at the end of each ${range === '30d' ? 'day' : range === '90d' ? 'week' : 'month'} for the ${rangeLabels[range]}, ending at ${formatNumber(audience.totals.contacts)}.`"
            />
        </UCard>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">List and segment size</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('list_sizes', 'line', 'List and segment size')"
                    />
                </div>
            </template>
            <UChart
                type="line"
                :data="audience.list_growth.rows"
                index="label"
                :categories="audience.list_growth.categories"
                :height="220"
                :format="formatNumber"
                aria-label="List and segment size over time"
                :aria-description="`${bucketLabels[range]} member count from membership history for ${audience.list_growth.categories.map((item) => item.label).join(', ')}.`"
            />
        </UCard>

        <UCard :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Lists and segments</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('list_sizes', 'table', 'Lists and segments')"
                    />
                </div>
            </template>
            <UTable :data="audience.lists" :columns="listColumns" :ui="{ td: 'py-2.5' }">
                <template #name-cell="{ row }">
                    <span class="flex items-center gap-2">
                        <Link
                            v-if="row.original.kind === 'list' || canManage"
                            :href="listHref(row.original)"
                            class="font-medium text-highlighted hover:underline"
                        >
                            {{ row.original.name }}
                        </Link>
                        <span v-else class="font-medium text-highlighted">{{ row.original.name }}</span>
                        <StatusBadge tone="neutral" :dot="false">
                            {{ row.original.kind === 'list' ? 'Static list' : 'Segment' }}
                        </StatusBadge>
                    </span>
                </template>
                <template #start-cell="{ row }">{{ formatNumber(row.original.start) }}</template>
                <template #end-cell="{ row }">
                    <span class="text-highlighted">{{ formatNumber(row.original.end) }}</span>
                </template>
                <template #joined-cell="{ row }">{{ formatNumber(row.original.joined) }}</template>
                <template #left-cell="{ row }">{{ formatNumber(row.original.left) }}</template>
                <template #net-cell="{ row }">
                    <span :class="row.original.joined - row.original.left > 0 ? 'text-success' : 'text-muted'">
                        {{ signed(row.original.joined - row.original.left) }}
                    </span>
                </template>
                <template #empty>
                    <p class="text-sm text-muted">No lists or segments yet. Create one from Lists and segments.</p>
                </template>
            </UTable>
        </UCard>
    </template>

    <template v-else-if="tab === 'reps'">
        <USelect
            v-model="team"
            :items="teamItems"
            value-key="value"
            icon="i-lucide-users"
            aria-label="Filter by team"
            class="w-full sm:w-48"
        />

        <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <StatCard label="Sequence emails sent" :value="formatNumber(repTotals.emails_sent)" />
            <StatCard
                label="Replies"
                :value="formatNumber(repTotals.replies)"
                :hint="share(repTotals.replies, repTotals.emails_sent, ' reply rate')"
            />
            <StatCard label="Tasks completed" :value="formatNumber(repTotals.tasks_completed)" />
            <StatCard label="Leads worked" :value="formatNumber(repTotals.leads_worked)" />
        </section>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Sequence emails and replies by rep</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('rep_activity', 'bar', 'Sequence emails and replies by rep')"
                    />
                </div>
            </template>
            <UChart
                type="bar"
                :data="repSeries"
                index="name"
                :categories="repCategories"
                :height="220"
                :format="formatNumber"
                aria-label="Sequence emails and replies by rep"
                :aria-description="`Sequence emails sent and replies received per rep for the ${rangeLabels[range]}, ${visibleTeams.map((item) => item.name).join(' and ')}.`"
            />
        </UCard>

        <UCard :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Activity by team</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('rep_activity', 'table', 'Activity by team')"
                    />
                </div>
            </template>
            <UTable
                :data="repRows"
                :columns="repColumns"
                :meta="repTableMeta"
                :get-row-id="(row: RepRow) => row.key"
                :ui="{ td: 'py-2.5' }"
            >
                <template #name-cell="{ row }">
                    <div v-if="row.original.team">
                        <span class="block font-medium text-highlighted">{{ row.original.name }}</span>
                        <span class="block text-xs text-muted">{{ row.original.note }}</span>
                    </div>
                    <span v-else class="flex items-center gap-2 pl-4">
                        {{ row.original.name }}
                        <span v-if="row.original.note" class="text-xs text-muted">{{ row.original.note }}</span>
                    </span>
                </template>
                <template #emails_sent-cell="{ row }">
                    <span :class="row.original.team && 'font-medium text-highlighted'">
                        {{ formatNumber(row.original.emails_sent) }}
                    </span>
                </template>
                <template #replies-cell="{ row }">
                    <span :class="row.original.team && 'font-medium text-highlighted'">
                        {{ formatNumber(row.original.replies) }}
                    </span>
                </template>
                <template #reply_rate-cell="{ row }">
                    <span :class="row.original.team && 'font-medium text-highlighted'">
                        {{ share(row.original.replies, row.original.emails_sent) }}
                    </span>
                </template>
                <template #tasks_completed-cell="{ row }">
                    <span :class="row.original.team && 'font-medium text-highlighted'">
                        {{ formatNumber(row.original.tasks_completed) }}
                    </span>
                </template>
                <template #leads_worked-cell="{ row }">
                    <span :class="row.original.team && 'font-medium text-highlighted'">
                        {{ formatNumber(row.original.leads_worked) }}
                    </span>
                </template>
                <template #empty>
                    <p class="text-sm text-muted">No rep activity in this period. Pick a longer date range.</p>
                </template>
            </UTable>
        </UCard>
    </template>

    <template v-else>
        <section class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <StatCard v-if="customers" label="New customers" :value="formatNumber(customers.entered)" />
            <StatCard
                label="Lead to customer"
                :value="share(funnel.leads_won_over, funnel.new_leads)"
                :hint="`Of ${plural(funnel.new_leads, 'new lead')}`"
            />
            <StatCard
                label="Median time from lead to customer"
                :value="
                    funnel.lead_to_customer_days === null ? 'No data yet' : plural(funnel.lead_to_customer_days, 'day')
                "
            />
        </section>

        <UCard>
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Conversion between stages</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('lifecycle_funnel', 'bar', 'Conversion between stages')"
                    />
                </div>
            </template>
            <ol class="flex flex-col" aria-label="Lifecycle funnel">
                <li v-for="(stage, index) in funnel.stages" :key="stage.stage">
                    <div
                        class="grid grid-cols-[5.5rem_minmax(0,1fr)_4rem] items-center gap-3 text-sm sm:grid-cols-[7rem_minmax(0,1fr)_5rem]"
                    >
                        <span class="text-highlighted">{{ lifecycleStages[stage.stage].label }}</span>
                        <div class="h-6 overflow-hidden rounded-sm bg-elevated" aria-hidden="true">
                            <div class="h-full rounded-sm bg-primary" :style="{ width: funnelWidth(stage.entered) }" />
                        </div>
                        <span class="text-right text-highlighted tabular-nums">{{ formatNumber(stage.entered) }}</span>
                    </div>
                    <p
                        v-if="stage.converted !== null"
                        class="flex items-center gap-1.5 py-1.5 pl-[6.25rem] text-xs text-muted sm:pl-[7.75rem]"
                    >
                        <UIcon name="i-lucide-arrow-down" class="size-3.5 shrink-0" aria-hidden="true" />
                        {{ share(stage.converted, stage.entered) }} moved to {{ nextStage(index) }}
                    </p>
                </li>
            </ol>
        </UCard>

        <UCard :ui="{ body: 'p-0 sm:p-0' }">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                    <h2 class="text-sm font-semibold text-highlighted">Stages</h2>
                    <UButton
                        label="Add to dashboard"
                        icon="i-lucide-layout-dashboard"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="addToDashboard('lifecycle_funnel', 'table', 'Stages')"
                    />
                </div>
            </template>
            <UTable :data="funnel.stages" :columns="stageColumns" :ui="{ td: 'py-2.5' }">
                <template #stage-cell="{ row }">
                    <StatusBadge :tone="lifecycleStages[row.original.stage].tone">
                        {{ lifecycleStages[row.original.stage].label }}
                    </StatusBadge>
                </template>
                <template #entered-cell="{ row }">{{ formatNumber(row.original.entered) }}</template>
                <template #converted-cell="{ row }">
                    <span v-if="row.original.converted !== null">{{ formatNumber(row.original.converted) }}</span>
                    <span v-else class="text-muted">Last stage</span>
                </template>
                <template #conversion-cell="{ row }">
                    <span v-if="row.original.converted !== null">
                        {{ share(row.original.converted, row.original.entered) }}
                    </span>
                </template>
                <template #median_days-cell="{ row }">
                    <span v-if="row.original.median_days !== null">{{ plural(row.original.median_days, 'day') }}</span>
                </template>
                <template #empty>
                    <p class="text-sm text-muted">No stage changes in this period. Pick a longer date range.</p>
                </template>
            </UTable>
        </UCard>
    </template>

    <UModal
        v-model:open="addOpen"
        :title="addTarget ? `Add “${addTarget.title}” to a dashboard` : 'Add to dashboard'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <URadioGroup
                v-if="dashboardItems.length"
                v-model="chosenDashboard"
                legend="Dashboard"
                :items="dashboardItems"
                variant="card"
            />
            <div v-else class="flex flex-col items-start gap-3">
                <p class="text-sm text-muted">You don't have a dashboard yet. Create one first.</p>
                <UButton label="New dashboard" icon="i-lucide-plus" size="sm" to="/dashboards" />
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
            <UButton label="Add to dashboard" :disabled="!chosenDashboard" :loading="adding" @click="confirmAdd" />
        </template>
    </UModal>
</template>
