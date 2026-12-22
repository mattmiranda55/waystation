<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber, formatPercent, plural, ratio } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated } from '@/types';

type Outcome = 'new' | 'updated';
type OutcomeFilter = 'all' | Outcome;

interface Submission {
    id: number;
    contact: { id: number; name: string; email: string };
    outcome: Outcome;
    fields: { label: string; value: string }[];
    page_url: string | null;
    submitted_at: string;
}

const props = defineProps<{
    form: {
        id: number;
        name: string;
        status: 'active' | 'paused';
        list: { id: number; name: string } | null;
        created_at: string;
        created_by: { id: number; name: string };
    };
    stats: {
        submissions_30d: number;
        new_contacts_30d: number;
        updated_contacts_30d: number;
        submissions_total: number;
        trend: number[];
    };
    filters: { search: string; outcome: OutcomeFilter; sort: string };
    counts: Record<OutcomeFilter, number>;
    exportColumns: ExportColumn[];
    submissions: Paginated & { data: Submission[] };
}>();

const confirm = useConfirm();
const canManage = useCanManageMarketing();

const outcome = ref(props.filters.outcome);
const search = ref(props.filters.search);

const { page, perPage, sorting } = useServerTable({
    url: () => `/forms/${props.form.id}`,
    page: props.submissions.page,
    perPage: props.submissions.per_page,
    sort: props.filters.sort,
    filters: { outcome },
    search,
});

const outcomeLabels: Record<OutcomeFilter, string> = { all: 'All', new: 'New contacts', updated: 'Updated' };

const tabs = computed(() =>
    (Object.keys(outcomeLabels) as OutcomeFilter[]).map((value) => ({
        value,
        label: outcomeLabels[value],
        badge: { label: formatNumber(props.counts[value]), color: 'neutral' as const, variant: 'subtle' as const },
    })),
);

const filtered = computed(() => outcome.value !== 'all' || search.value !== '');

function clearFilters() {
    outcome.value = 'all';
    search.value = '';
}

function share(part: number) {
    const value = ratio(part, props.stats.submissions_30d);
    return value === null ? undefined : `${formatPercent(value)} of submissions`;
}

const columns: TableColumn<Submission>[] = [
    { id: 'contact', header: 'Contact' },
    { accessorKey: 'outcome', header: 'Result' },
    { id: 'fields', header: 'Fields submitted' },
    { accessorKey: 'page_url', header: 'Page' },
    { accessorKey: 'submitted_at', header: 'Submitted' },
];

function shortUrl(url: string) {
    return url.replace(/^https?:\/\//, '').replace(/\/$/, '');
}

async function togglePause() {
    const url = `/forms/${props.form.id}/pause`;
    if (props.form.status === 'paused') {
        router.delete(url, { preserveScroll: true });
        return;
    }

    const confirmed = await confirm({
        title: 'Pause this form?',
        description:
            'Visitors see a message that the form is closed and nothing they send is saved. Resume it any time.',
        confirmLabel: 'Pause form',
        color: 'warning',
    });
    if (confirmed) {
        router.post(url, {}, { preserveScroll: true });
    }
}

async function destroy() {
    const confirmed = await confirm({
        title: `Delete ${props.form.name}?`,
        description:
            "The form stops working everywhere it's embedded. Leads it already sent stay in the inbox. This can't be undone.",
        confirmLabel: 'Delete form',
    });
    if (confirmed) {
        router.delete(`/forms/${props.form.id}`);
    }
}

const exportOpen = ref(false);
</script>

<template>
    <Head :title="form.name" />

    <PageHeader :title="form.name" :back="{ href: '/forms', label: 'Forms' }">
        <template #badges>
            <StatusBadge :tone="form.status === 'active' ? 'ok' : 'warn'">
                {{ form.status === 'active' ? 'Active' : 'Paused' }}
            </StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Created by {{ form.created_by.name }} on {{ formatDate(form.created_at) }}.
                <template v-if="form.list">
                    Adds contacts to
                    <Link :href="`/lists/${form.list.id}`" class="text-highlighted hover:underline">{{
                        form.list.name
                    }}</Link
                    >.
                </template>
            </p>
        </template>
        <template #actions>
            <UButton
                label="Hosted page"
                icon="i-lucide-external-link"
                color="neutral"
                variant="ghost"
                :to="`/f/${form.id}`"
                target="_blank"
            />
            <UButton
                v-if="canManage"
                :label="form.status === 'paused' ? 'Resume form' : 'Pause form'"
                :icon="form.status === 'paused' ? 'i-lucide-play' : 'i-lucide-pause'"
                color="neutral"
                variant="outline"
                @click="togglePause"
            />
            <UButton
                v-if="canManage"
                label="Delete"
                icon="i-lucide-trash-2"
                color="error"
                variant="ghost"
                @click="destroy"
            />
            <UButton v-if="canManage" label="Edit form" icon="i-lucide-pencil" :to="`/forms/${form.id}/edit`" />
        </template>
    </PageHeader>

    <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard
            label="Submissions"
            :value="formatNumber(stats.submissions_30d)"
            hint="Last 30 days"
            :trend="stats.trend"
        />
        <StatCard
            label="New contacts"
            :value="formatNumber(stats.new_contacts_30d)"
            :hint="share(stats.new_contacts_30d)"
            swatch="bg-success"
        />
        <StatCard
            label="Updated contacts"
            :value="formatNumber(stats.updated_contacts_30d)"
            :hint="share(stats.updated_contacts_30d)"
            swatch="bg-info"
        />
        <StatCard
            label="All time"
            :value="formatNumber(stats.submissions_total)"
            :hint="`Since ${formatDate(form.created_at)}`"
        />
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-lg font-semibold text-highlighted">Submissions</h2>
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                size="sm"
                @click="exportOpen = true"
            />
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="outcome" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name or email…"
                aria-label="Search submissions"
                class="w-full sm:w-72"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="submissions.data"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                :ui="{ td: 'py-2.5' }"
            >
                <template #submitted_at-header="{ column }">
                    <SortHeader :column="column" label="Submitted" />
                </template>

                <template #contact-cell="{ row }">
                    <div class="flex items-center gap-3">
                        <UAvatar :alt="row.original.contact.name" size="sm" class="bg-primary/10 text-primary" />
                        <span class="min-w-0">
                            <Link
                                :href="`/contacts/${row.original.contact.id}`"
                                class="font-medium text-highlighted hover:underline"
                            >
                                {{ row.original.contact.name }}
                            </Link>
                            <span class="block font-mono text-xs text-muted" translate="no">
                                {{ row.original.contact.email }}
                            </span>
                        </span>
                    </div>
                </template>
                <template #outcome-cell="{ row }">
                    <StatusBadge :tone="row.original.outcome === 'new' ? 'ok' : 'info'">
                        {{ row.original.outcome === 'new' ? 'New' : 'Updated' }}
                    </StatusBadge>
                </template>
                <template #fields-cell="{ row }">
                    <span v-if="row.original.fields.length === 0" class="text-muted">None</span>
                    <UPopover v-else>
                        <UButton
                            :label="plural(row.original.fields.length, 'field')"
                            trailing-icon="i-lucide-chevron-down"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            class="-mx-2"
                        />
                        <template #content>
                            <dl class="grid max-w-80 grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1.5 p-3 text-sm">
                                <template v-for="field in row.original.fields" :key="field.label">
                                    <dt class="text-muted">{{ field.label }}</dt>
                                    <dd class="break-words text-highlighted">{{ field.value }}</dd>
                                </template>
                            </dl>
                        </template>
                    </UPopover>
                </template>
                <template #page_url-cell="{ row }">
                    <span
                        v-if="row.original.page_url"
                        class="block max-w-56 truncate font-mono text-xs text-muted"
                        :title="row.original.page_url"
                        translate="no"
                    >
                        {{ shortUrl(row.original.page_url) }}
                    </span>
                </template>
                <template #submitted_at-cell="{ row }">
                    <time :datetime="row.original.submitted_at" class="text-muted tabular-nums">
                        {{ formatDateTime(row.original.submitted_at) }}
                    </time>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No submissions match these filters.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No submissions yet. Embed the form on your site to start.</p>
                        <UButton
                            v-if="canManage"
                            label="Get embed code"
                            icon="i-lucide-code"
                            size="sm"
                            :to="`/forms/${form.id}/edit`"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="submissions.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        :url="`/forms/${form.id}/export`"
        singular="submission"
        :count="submissions.total"
        :filtered="filtered"
        :columns="exportColumns"
    />
</template>
