<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import EmailFileButton from '@/components/EmailFileButton.vue';
import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, plural, suppressionReasons } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import { triggerHref, triggerIcon, type Trigger } from '@/lib/triggers';
import type { Paginated, SuppressionReason } from '@/types';

interface Suppression {
    id: number;
    email: string;
    domain: string;
    reason: SuppressionReason;
    source: string;
    suppressed_at: string;
    contact: { id: number; name: string } | null;
    trigger: Trigger | null;
    detail: string | null;
}

const props = defineProps<{
    canRemove: boolean;
    filters: {
        search: string;
        reasons: SuppressionReason[];
        sources: string[];
        triggers: string[];
        period: string;
        sort: string;
    };
    sources: { value: string; label: string }[];
    summary: {
        total: number;
        reasons: { reason: SuppressionReason; count: number }[];
        sources: { label: string; count: number }[];
    };
    suppressions: Paginated & { data: Suppression[] };
    history: ({ label: string } & Record<SuppressionReason, number>)[];
    triggers: Trigger[];
    exportColumns: ExportColumn[];
}>();

const search = ref(props.filters.search);
const selectedReasons = ref(props.filters.reasons);
const selectedSources = ref(props.filters.sources);
const selectedTriggers = ref(props.filters.triggers);
const period = ref(props.filters.period);

const { page, perPage, sorting, rowSelection, selectedIds, getRowId } = useServerTable({
    url: () => '/suppressions',
    page: props.suppressions.page,
    perPage: props.suppressions.per_page,
    sort: props.filters.sort,
    search,
    filters: { reasons: selectedReasons, sources: selectedSources, triggers: selectedTriggers, period },
});

const filtered = computed(
    () =>
        !!search.value ||
        selectedReasons.value.length > 0 ||
        selectedSources.value.length > 0 ||
        selectedTriggers.value.length > 0 ||
        period.value !== 'all',
);

function clearFilters() {
    search.value = '';
    selectedReasons.value = [];
    selectedSources.value = [];
    selectedTriggers.value = [];
    period.value = 'all';
}

const reasonOptions = Object.entries(suppressionReasons).map(([value, { label }]) => ({ value, label }));
const periodOptions = [
    { value: 'all', label: 'Any time' },
    { value: '7d', label: 'Last 7 days' },
    { value: '30d', label: 'Last 30 days' },
    { value: '90d', label: 'Last 90 days' },
    { value: '12m', label: 'Last 12 months' },
];

const historyCategories = [
    { key: 'unsubscribe' as const, label: suppressionReasons.unsubscribe.label, color: 'neutral' },
    { key: 'hard_bounce' as const, label: suppressionReasons.hard_bounce.label, color: 'error' },
    { key: 'complaint' as const, label: suppressionReasons.complaint.label, color: 'warning' },
    { key: 'manual' as const, label: suppressionReasons.manual.label, color: 'info' },
];
const historyPeriod = computed(() => {
    const option = periodOptions.find((item) => item.value === props.filters.period);

    return !option || option.value === 'all' ? 'last 12 months' : option.label.toLowerCase();
});

const swatches: Record<SuppressionReason, string> = {
    unsubscribe: 'bg-(--ui-text-muted)',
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
    { id: 'contact', accessorFn: (row) => row.contact?.name, header: 'Contact' },
    { id: 'trigger', accessorFn: (row) => row.trigger?.name, header: 'Triggered by' },
    { accessorKey: 'detail', header: 'Detail' },
];

const triggerOptions = props.triggers.map((trigger) => ({
    value: `${trigger.type}:${trigger.id}`,
    label: trigger.name,
    icon: triggerIcon(trigger),
}));

const exportOpen = ref(false);

const addOpen = ref(false);
const adding = ref(false);
const addForm = ref<{ emails: string; reason: SuppressionReason; trigger: string | undefined; note: string }>({
    emails: '',
    reason: 'manual',
    trigger: undefined,
    note: '',
});
const addEmails = computed(() => addForm.value.emails.split(/[\s,;]+/).filter(Boolean));
const addCount = computed(() => addEmails.value.filter((line) => line.includes('@')).length);
const addErrors = ref<Record<string, string>>({});
const addEmailsError = computed(() => {
    const key = Object.keys(addErrors.value).find((name) => name.startsWith('emails'));
    if (!key) {
        return undefined;
    }

    return addErrors.value[key];
});

function validateAdd(): FormError[] {
    return addCount.value ? [] : [{ name: 'emails', message: 'Enter at least one email address.' }];
}

function addSuppressions() {
    router.post(
        '/suppressions',
        {
            emails: addEmails.value,
            reason: addForm.value.reason,
            note: addForm.value.note || null,
            trigger: addForm.value.trigger || null,
        },
        {
            preserveScroll: true,
            onStart: () => (adding.value = true),
            onFinish: () => (adding.value = false),
            onError: (errors) => (addErrors.value = errors),
            onSuccess: () => {
                addErrors.value = {};
                addOpen.value = false;
                addForm.value = { emails: '', reason: 'manual', trigger: undefined, note: '' };
            },
        },
    );
}

const selectedRows = computed(() => props.suppressions.data.filter((row) => selectedIds.value.includes(row.id)));
const riskyCount = computed(
    () => selectedRows.value.filter((row) => row.reason === 'hard_bounce' || row.reason === 'complaint').length,
);

const removeOpen = ref(false);
const removing = ref(false);
const removal = ref({ note: '' });

function validateRemoval(state: typeof removal.value): FormError[] {
    return state.note.trim() ? [] : [{ name: 'note', message: 'Add a note so others know why these were removed.' }];
}

function removeSelected() {
    router.post(
        '/suppression-removal',
        { suppressions: selectedIds.value, note: removal.value.note },
        {
            preserveScroll: true,
            onStart: () => (removing.value = true),
            onFinish: () => (removing.value = false),
            onSuccess: () => {
                removeOpen.value = false;
                removal.value = { note: '' };
                rowSelection.value = {};
            },
        },
    );
}

function appendEmails(emails: string[]) {
    addForm.value.emails = [addForm.value.emails.trim(), ...emails].filter((line) => line !== '').join('\n');
}
</script>

<template>
    <Head title="Suppressions" />

    <PageHeader title="Suppressions" :description="plural(summary.total, 'address', 'addresses')">
        <template #actions>
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
            <UButton v-if="canRemove" label="Add suppressions" icon="i-lucide-plus" @click="addOpen = true" />
        </template>
    </PageHeader>

    <section class="grid grid-cols-2 gap-3 xl:grid-cols-4">
        <StatCard
            v-for="row in summary.reasons"
            :key="row.reason"
            :label="suppressionReasons[row.reason].label"
            :value="formatNumber(row.count)"
            :swatch="swatches[row.reason]"
        />
    </section>

    <UCard>
        <template #header>
            <h2 class="text-sm font-semibold text-highlighted">Added in the {{ historyPeriod }}</h2>
        </template>
        <UChart
            type="bar"
            stacked
            :data="history"
            index="label"
            :categories="historyCategories"
            :height="180"
            :format="formatNumber"
            aria-label="Suppressions added over time"
            :aria-description="`Addresses added in the ${historyPeriod}, split by reason${filtered ? ', for the current filters' : ''}.`"
        />
    </UCard>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-2">
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search email or @domain…"
                aria-label="Search suppressions"
                spellcheck="false"
                class="w-full sm:w-72"
            />
            <USelectMenu
                v-model="selectedReasons"
                :items="reasonOptions"
                value-key="value"
                multiple
                placeholder="Reason"
                aria-label="Filter by reason"
                :search-input="false"
                class="w-44"
            />
            <USelectMenu
                v-model="selectedSources"
                :items="sources"
                value-key="value"
                multiple
                placeholder="Source"
                aria-label="Filter by source"
                :search-input="false"
                class="w-52"
            />
            <USelectMenu
                v-if="triggers.length"
                v-model="selectedTriggers"
                :items="triggerOptions"
                value-key="value"
                multiple
                placeholder="Triggered by"
                aria-label="Filter by broadcast, drip campaign or sequence"
                class="w-52"
            />
            <USelect v-model="period" :items="periodOptions" aria-label="Filter by date" class="w-40" />
            <UButton
                v-if="filtered"
                label="Clear filters"
                color="neutral"
                variant="ghost"
                size="sm"
                @click="clearFilters"
            />
        </div>

        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted">
            <h2 class="font-medium">By source</h2>
            <dl class="contents">
                <div v-for="source in summary.sources" :key="source.label" class="flex items-center gap-1.5">
                    <dt>{{ source.label }}</dt>
                    <dd class="text-highlighted tabular-nums">{{ formatNumber(source.count) }}</dd>
                </div>
            </dl>
        </div>

        <div
            v-if="selectedIds.length"
            class="flex items-center justify-between rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
        >
            <span>{{ formatNumber(selectedIds.length) }} selected</span>
            <div class="flex items-center gap-1">
                <UButton
                    v-if="canRemove"
                    label="Remove from list"
                    icon="i-lucide-shield-off"
                    color="error"
                    variant="ghost"
                    size="sm"
                    @click="removeOpen = true"
                />
                <span v-else class="flex items-center gap-1.5 px-2 text-xs text-muted">
                    <UIcon name="i-lucide-lock" class="size-3.5" />
                    Only admins, managers and marketing can remove addresses
                </span>
                <UButton
                    label="Export"
                    icon="i-lucide-download"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="exportOpen = true"
                />
                <UButton label="Clear selection" color="neutral" variant="ghost" size="sm" @click="rowSelection = {}" />
            </div>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:row-selection="rowSelection"
                v-model:sorting="sorting"
                :data="suppressions.data"
                :columns="columns"
                :get-row-id="getRowId"
                :sorting-options="{ manualSorting: true }"
                :ui="{ td: 'py-2.5' }"
            >
                <template #select-header="{ table }">
                    <UCheckbox
                        :model-value="
                            table.getIsSomePageRowsSelected() ? 'indeterminate' : table.getIsAllPageRowsSelected()
                        "
                        aria-label="Select all on this page"
                        @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                    />
                </template>
                <template #select-cell="{ row }">
                    <UCheckbox
                        :model-value="row.getIsSelected()"
                        :aria-label="`Select ${row.original.email}`"
                        @update:model-value="(value) => row.toggleSelected(!!value)"
                    />
                </template>
                <template #email-header="{ column }"><SortHeader :column="column" label="Email" /></template>
                <template #reason-header="{ column }"><SortHeader :column="column" label="Reason" /></template>
                <template #source-header="{ column }"><SortHeader :column="column" label="Source" /></template>
                <template #suppressed_at-header="{ column }">
                    <SortHeader :column="column" label="Suppressed" />
                </template>

                <template #contact-header="{ column }"><SortHeader :column="column" label="Contact" /></template>
                <template #trigger-header="{ column }"><SortHeader :column="column" label="Triggered by" /></template>
                <template #detail-header="{ column }"><SortHeader :column="column" label="Detail" /></template>

                <template #email-cell="{ row }">
                    <Link
                        :href="`/suppressions/${row.original.id}`"
                        class="font-mono text-[13px] text-highlighted hover:underline"
                        translate="no"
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
                    <time :datetime="row.original.suppressed_at" class="text-muted tabular-nums">
                        {{ formatDateTime(row.original.suppressed_at) }}
                    </time>
                </template>
                <template #contact-cell="{ row }">
                    <Link
                        v-if="row.original.contact"
                        :href="`/contacts/${row.original.contact.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.contact.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #trigger-cell="{ row }">
                    <span v-if="row.original.trigger" class="flex items-center gap-1.5">
                        <UIcon :name="triggerIcon(row.original.trigger)" class="size-3.5 text-muted" />
                        <Link :href="triggerHref(row.original.trigger)" class="text-primary hover:underline">
                            {{ row.original.trigger.name }}
                        </Link>
                    </span>
                    <span v-else class="text-muted">None</span>
                </template>

                <template #detail-cell="{ row }">
                    <span
                        v-if="row.original.detail"
                        :title="row.original.detail"
                        class="block max-w-56 truncate text-muted"
                    >
                        {{ row.original.detail }}
                    </span>
                    <span v-else class="text-muted">None</span>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No suppressed addresses match these filters.</p>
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
                            No suppressed addresses yet. Bounces, complaints and unsubscribes are added here
                            automatically.
                        </p>
                        <UButton
                            v-if="canRemove"
                            label="Add suppressions"
                            icon="i-lucide-plus"
                            size="sm"
                            @click="addOpen = true"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="suppressions.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        url="/suppressions/export"
        singular="address"
        plural="addresses"
        :count="suppressions.total"
        :filtered="filtered"
        :selected="selectedIds"
        :columns="exportColumns"
    />

    <UModal v-model:open="addOpen" title="Add suppressions" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="add-suppressions"
                :state="addForm"
                :validate="validateAdd"
                class="flex flex-col gap-4"
                @submit="addSuppressions"
            >
                <UFormField
                    label="Email addresses"
                    name="emails"
                    required
                    :hint="plural(addCount, 'address', 'addresses')"
                    :error="addEmailsError"
                >
                    <UTextarea
                        v-model="addForm.emails"
                        name="emails"
                        :rows="6"
                        placeholder="One per line, or separated by commas…"
                        spellcheck="false"
                        autocomplete="off"
                        class="w-full"
                        :ui="{ base: 'font-mono text-sm' }"
                    />
                </UFormField>
                <EmailFileButton @emails="appendEmails" />
                <div class="grid gap-4 sm:grid-cols-2">
                    <UFormField label="Reason" name="reason">
                        <USelect v-model="addForm.reason" name="reason" :items="reasonOptions" class="w-full" />
                    </UFormField>
                    <UFormField v-if="triggerOptions.length" label="Triggered by" name="trigger" hint="Optional">
                        <USelectMenu
                            v-model="addForm.trigger"
                            :items="triggerOptions"
                            value-key="value"
                            placeholder="None"
                            class="w-full"
                        />
                    </UFormField>
                </div>
                <UFormField label="Note" name="note">
                    <UInput
                        v-model="addForm.note"
                        name="note"
                        placeholder="Why these addresses are being suppressed…"
                        autocomplete="off"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
            <UButton
                type="submit"
                form="add-suppressions"
                :label="addCount ? `Suppress ${plural(addCount, 'address', 'addresses')}` : 'Suppress addresses'"
                :loading="adding"
            />
        </template>
    </UModal>

    <UModal v-model:open="removeOpen" title="Remove from suppression list" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="remove-suppressions"
                :state="removal"
                :validate="validateRemoval"
                class="flex flex-col gap-4"
                @submit="removeSelected"
            >
                <p class="text-sm">
                    {{ plural(selectedIds.length, 'address', 'addresses') }} will be able to receive email again. Your
                    note is kept in each address's history.
                </p>
                <UAlert
                    v-if="riskyCount"
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    :title="`${plural(riskyCount, 'address', 'addresses')} bounced or marked your email as spam`"
                    description="Sending to them again can hurt your sender reputation. Remove them only if you know they can and want to receive email."
                />
                <UFormField label="Note" name="note" required>
                    <UTextarea
                        v-model="removal.note"
                        name="note"
                        :rows="3"
                        placeholder="Why these are being removed…"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="removeOpen = false" />
            <UButton
                type="submit"
                form="remove-suppressions"
                :label="`Remove ${plural(selectedIds.length, 'address', 'addresses')}`"
                color="error"
                :loading="removing"
            />
        </template>
    </UModal>
</template>
