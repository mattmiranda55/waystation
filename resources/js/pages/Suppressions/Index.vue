<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, suppressionReasons } from '@/lib/format';
import type { Paginated, SuppressionReason } from '@/types';

interface Suppression {
    id: number;
    email: string;
    domain: string;
    reason: SuppressionReason;
    source: string;
    suppressed_at: string;
    contact: { id: number; name: string } | null;
    trigger: { type: 'campaign' | 'sequence'; id: number; name: string } | null;
    detail: string;
}

const props = defineProps<{
    filters: { search: string; reasons: SuppressionReason[]; sources: string[]; period: string };
    sources: { value: string; label: string }[];
    summary: {
        total: number;
        reasons: { reason: SuppressionReason; count: number; trend: number[] }[];
        sources: { label: string; count: number }[];
    };
    suppressions: Paginated & { data: Suppression[] };
    triggers: { type: 'campaign' | 'sequence'; id: number; name: string }[];
}>();

const search = ref(props.filters.search);
const selectedReasons = ref(props.filters.reasons);
const selectedSources = ref(props.filters.sources);
const period = ref(props.filters.period);
const page = ref(props.suppressions.page);
const perPage = ref(props.suppressions.per_page);
const sorting = ref([{ id: 'suppressed_at', desc: true }]);
const rowSelection = ref<Record<string, boolean>>({});
const selectedCount = computed(() => Object.values(rowSelection.value).filter(Boolean).length);

const reasonOptions = Object.entries(suppressionReasons).map(([value, { label }]) => ({ value, label }));
const periodOptions = [
    { value: 'all', label: 'Any time' },
    { value: '7d', label: 'Last 7 days' },
    { value: '30d', label: 'Last 30 days' },
    { value: '90d', label: 'Last 90 days' },
    { value: '12m', label: 'Last 12 months' },
];

const swatches: Record<SuppressionReason, string> = {
    unsubscribe: 'bg-neutral-500',
    hard_bounce: 'bg-error',
    complaint: 'bg-warning',
    manual: 'bg-info',
};

const columns: TableColumn<Suppression>[] = [
    { id: 'select' },
    { accessorKey: 'email', header: 'Email' },
    { accessorKey: 'reason', header: 'Reason' },
    { accessorKey: 'source', header: 'Source' },
    { accessorKey: 'suppressed_at', header: 'Suppressed' },
    { id: 'contact', header: 'Contact' },
    { id: 'trigger', header: 'Triggered by' },
];

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([selectedReasons, selectedSources, period, page, perPage, sorting], applyFilters, { deep: true });

function applyFilters() {
    router.get(
        '/suppressions',
        {
            search: search.value,
            reasons: selectedReasons.value,
            sources: selectedSources.value,
            period: period.value,
            page: page.value,
            per_page: perPage.value,
            sort: sorting.value.map((sort) => (sort.desc ? `-${sort.id}` : sort.id)).join(','),
        },
        { preserveState: true, replace: true },
    );
}

const addOpen = ref(false);
const addEmails = ref('');
const addNote = ref('');
const addReason = ref<SuppressionReason>('manual');
const addTrigger = ref<string>();
const triggerOptions = props.triggers.map((trigger) => ({
    value: `${trigger.type}:${trigger.id}`,
    label: trigger.name,
    icon: trigger.type === 'campaign' ? 'i-lucide-send' : 'i-lucide-route',
}));
const addCount = computed(() => addEmails.value.split(/[\s,;]+/).filter((line) => line.includes('@')).length);

const removeOpen = ref(false);
const removeNote = ref('');
</script>

<template>
    <Head title="Suppressions" />

    <PageHeader title="Suppressions" :description="`${formatNumber(summary.total)} addresses`">
        <template #actions>
            <UButton label="Export CSV" icon="i-lucide-download" color="neutral" variant="outline" />
            <UButton label="Add suppressions" icon="i-lucide-plus" @click="addOpen = true" />
        </template>
    </PageHeader>

    <section class="grid grid-cols-2 gap-3 xl:grid-cols-4">
        <StatCard
            v-for="row in summary.reasons"
            :key="row.reason"
            :label="suppressionReasons[row.reason].label"
            :value="formatNumber(row.count)"
            :trend="row.trend"
            :swatch="swatches[row.reason]"
        />
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-2">
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search email or domain"
                class="w-full sm:w-72"
            />
            <USelectMenu
                v-model="selectedReasons"
                :items="reasonOptions"
                value-key="value"
                multiple
                placeholder="Reason"
                :search-input="false"
                class="w-44"
            />
            <USelectMenu
                v-model="selectedSources"
                :items="sources"
                value-key="value"
                multiple
                placeholder="Source"
                :search-input="false"
                class="w-52"
            />
            <USelect v-model="period" :items="periodOptions" class="w-40" />
            <div class="ml-auto hidden items-center gap-4 text-xs text-muted xl:flex">
                <span v-for="source in summary.sources" :key="source.label">
                    {{ source.label }}
                    <span class="font-mono text-highlighted">{{ formatNumber(source.count) }}</span>
                </span>
            </div>
        </div>

        <div
            v-if="selectedCount"
            class="flex items-center justify-between rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
        >
            <span>{{ selectedCount }} selected</span>
            <UButton
                label="Remove from list"
                icon="i-lucide-trash-2"
                color="error"
                variant="ghost"
                size="sm"
                @click="removeOpen = true"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:row-selection="rowSelection"
                v-model:sorting="sorting"
                :data="suppressions.data"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #select-header="{ table }">
                    <UCheckbox
                        :model-value="
                            table.getIsSomePageRowsSelected() ? 'indeterminate' : table.getIsAllPageRowsSelected()
                        "
                        aria-label="Select all"
                        @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                    />
                </template>
                <template #select-cell="{ row }">
                    <UCheckbox
                        :model-value="row.getIsSelected()"
                        aria-label="Select row"
                        @update:model-value="(value) => row.toggleSelected(!!value)"
                    />
                </template>
                <template #email-header="{ column }"><SortHeader :column="column" label="Email" /></template>
                <template #reason-header="{ column }"><SortHeader :column="column" label="Reason" /></template>
                <template #source-header="{ column }"><SortHeader :column="column" label="Source" /></template>
                <template #suppressed_at-header="{ column }">
                    <SortHeader :column="column" label="Suppressed" />
                </template>

                <template #email-cell="{ row }">
                    <Link
                        :href="`/suppressions/${row.original.id}`"
                        class="font-mono text-[13px] text-highlighted hover:underline"
                    >
                        {{ row.original.email }}
                    </Link>
                </template>
                <template #reason-cell="{ row }">
                    <StatusBadge :tone="suppressionReasons[row.original.reason].tone">
                        {{ suppressionReasons[row.original.reason].label }}
                    </StatusBadge>
                </template>
                <template #suppressed_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.suppressed_at) }}</span>
                </template>
                <template #contact-cell="{ row }">
                    <Link
                        v-if="row.original.contact"
                        :href="`/contacts/${row.original.contact.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.contact.name }}
                    </Link>
                    <span v-else class="text-dimmed">None</span>
                </template>
                <template #trigger-cell="{ row }">
                    <Link
                        v-if="row.original.trigger"
                        :href="`/campaigns/${row.original.trigger.id}`"
                        class="text-primary hover:underline"
                    >
                        {{ row.original.trigger.name }}
                    </Link>
                    <span v-else class="text-dimmed">None</span>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="suppressions.total" />
        </div>
    </section>

    <UModal v-model:open="addOpen" title="Add suppressions">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Email addresses" :hint="`${addCount} found`">
                    <UTextarea
                        v-model="addEmails"
                        :rows="6"
                        placeholder="One per line, or separated by commas"
                        class="w-full"
                        :ui="{ base: 'font-mono text-sm' }"
                    />
                </UFormField>
                <UButton
                    label="Upload a CSV instead"
                    icon="i-lucide-file-up"
                    color="neutral"
                    variant="link"
                    class="self-start px-0"
                />
                <div class="grid gap-4 sm:grid-cols-2">
                    <UFormField label="Reason">
                        <USelect v-model="addReason" :items="reasonOptions" class="w-full" />
                    </UFormField>
                    <UFormField label="Campaign or sequence" hint="Optional">
                        <USelectMenu
                            v-model="addTrigger"
                            :items="triggerOptions"
                            value-key="value"
                            placeholder="None"
                            class="w-full"
                        />
                    </UFormField>
                </div>
                <UFormField label="Note">
                    <UInput v-model="addNote" placeholder="Why these addresses are being suppressed" class="w-full" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
                <UButton :label="`Add ${addCount} addresses`" :disabled="addCount === 0" @click="addOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="removeOpen" title="Remove from suppression list">
        <template #body>
            <div class="flex flex-col gap-4">
                <p class="text-sm">
                    {{ selectedCount }} addresses will be able to receive email again. Your note is kept in each
                    address's history.
                </p>
                <UFormField label="Note" required>
                    <UTextarea
                        v-model="removeNote"
                        :rows="3"
                        placeholder="Why these are being removed"
                        class="w-full"
                    />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="removeOpen = false" />
                <UButton
                    :label="`Remove ${selectedCount} addresses`"
                    color="error"
                    :disabled="!removeNote.trim()"
                    @click="removeOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
