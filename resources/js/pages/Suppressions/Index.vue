<script setup lang="ts">
import { Head, Link, router } from '@inertiajs/vue3';
import { Download, Plus, Search, Trash2 } from 'lucide-vue-next';
import Button from 'primevue/button';
import Column from 'primevue/column';
import DataTable from 'primevue/datatable';
import DatePicker from 'primevue/datepicker';
import Dialog from 'primevue/dialog';
import FileUpload from 'primevue/fileupload';
import IconField from 'primevue/iconfield';
import InputIcon from 'primevue/inputicon';
import InputText from 'primevue/inputtext';
import MultiSelect from 'primevue/multiselect';
import Textarea from 'primevue/textarea';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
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
    filters: { search: string; reasons: SuppressionReason[]; sources: string[]; from: string | null; to: string | null };
    sources: { value: string; label: string }[];
    summary: {
        total: number;
        reasons: { reason: SuppressionReason; count: number; trend: number[] }[];
        sources: { label: string; count: number }[];
    };
    suppressions: Paginated & { data: Suppression[] };
}>();

const search = ref(props.filters.search);
const selectedReasons = ref(props.filters.reasons);
const selectedSources = ref(props.filters.sources);
const range = ref<Date[] | null>(null);
const selected = ref<Suppression[]>([]);

const reasonOptions = Object.entries(suppressionReasons).map(([value, { label }]) => ({ value, label }));

const swatches: Record<SuppressionReason, string> = {
    unsubscribe: 'bg-neutral-ink',
    hard_bounce: 'bg-danger-ink',
    complaint: 'bg-warn-ink',
    manual: 'bg-info-ink',
};

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([selectedReasons, selectedSources, range], applyFilters);

function applyFilters() {
    router.get(
        '/suppressions',
        { search: search.value, reasons: selectedReasons.value, sources: selectedSources.value },
        { preserveState: true, replace: true },
    );
}

const addOpen = ref(false);
const addEmails = ref('');
const addNote = ref('');
const addCount = computed(() => addEmails.value.split(/[\s,;]+/).filter((line) => line.includes('@')).length);

const removeOpen = ref(false);
const removeNote = ref('');
</script>

<template>
    <Head title="Suppressions" />

    <PageHeader
        title="Suppressions"
        :description="`${formatNumber(summary.total)} addresses. Every campaign and sequence send checks this list first.`"
    >
        <template #actions>
            <Button label="Export CSV" severity="secondary" outlined size="small">
                <template #icon><Download class="size-4" /></template>
            </Button>
            <Button label="Add suppressions" size="small" @click="addOpen = true">
                <template #icon><Plus class="size-4" /></template>
            </Button>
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
            <IconField class="w-full sm:w-72">
                <InputIcon><Search class="size-4" /></InputIcon>
                <InputText v-model="search" placeholder="Search email or domain" size="small" fluid />
            </IconField>
            <MultiSelect
                v-model="selectedReasons"
                :options="reasonOptions"
                option-label="label"
                option-value="value"
                placeholder="Reason"
                :max-selected-labels="1"
                selected-items-label="{0} reasons"
                size="small"
                class="w-44"
            />
            <MultiSelect
                v-model="selectedSources"
                :options="sources"
                option-label="label"
                option-value="value"
                placeholder="Source"
                :max-selected-labels="1"
                selected-items-label="{0} sources"
                size="small"
                class="w-48"
            />
            <DatePicker
                v-model="range"
                selection-mode="range"
                placeholder="Date range"
                date-format="M d, yy"
                size="small"
                show-button-bar
                class="w-56"
            />
            <div class="ml-auto hidden items-center gap-3 text-xs text-muted xl:flex">
                <span v-for="source in summary.sources" :key="source.label">
                    {{ source.label }} <span class="font-mono text-ink">{{ formatNumber(source.count) }}</span>
                </span>
            </div>
        </div>

        <div
            v-if="selected.length"
            class="flex items-center justify-between rounded-md border border-line bg-accent-soft px-4 py-2 text-sm text-accent-soft-ink"
        >
            <span>{{ selected.length }} selected</span>
            <Button label="Remove from list" severity="danger" text size="small" @click="removeOpen = true">
                <template #icon><Trash2 class="size-4" /></template>
            </Button>
        </div>

        <DataTable
            v-model:selection="selected"
            :value="suppressions.data"
            data-key="id"
            lazy
            paginator
            :rows="suppressions.per_page"
            :total-records="suppressions.total"
            removable-sort
            size="small"
            class="overflow-hidden rounded-md border border-line"
            row-hover
        >
            <Column selection-mode="multiple" header-style="width: 2.5rem" />
            <Column field="email" header="Email" sortable>
                <template #body="{ data }">
                    <Link :href="`/suppressions/${data.id}`" class="font-mono text-[13px] hover:underline">
                        {{ data.email }}
                    </Link>
                </template>
            </Column>
            <Column field="reason" header="Reason" sortable>
                <template #body="{ data }">
                    <StatusBadge :tone="suppressionReasons[data.reason as SuppressionReason].tone">
                        {{ suppressionReasons[data.reason as SuppressionReason].label }}
                    </StatusBadge>
                </template>
            </Column>
            <Column field="source" header="Source" sortable />
            <Column field="suppressed_at" header="Suppressed" sortable>
                <template #body="{ data }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(data.suppressed_at) }}</span>
                </template>
            </Column>
            <Column header="Contact">
                <template #body="{ data }">
                    <Link v-if="data.contact" :href="`/contacts/${data.contact.id}`" class="hover:underline">
                        {{ data.contact.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
            </Column>
            <Column header="Triggered by">
                <template #body="{ data }">
                    <Link
                        v-if="data.trigger"
                        :href="`/campaigns/${data.trigger.id}`"
                        class="text-accent hover:underline"
                    >
                        {{ data.trigger.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
            </Column>
            <Column field="detail" header="Detail">
                <template #body="{ data }">
                    <span class="block max-w-64 truncate text-muted" :title="data.detail">{{ data.detail }}</span>
                </template>
            </Column>
        </DataTable>
    </section>

    <Dialog v-model:visible="addOpen" modal header="Add suppressions" class="w-full max-w-lg">
        <div class="flex flex-col gap-4">
            <div class="flex flex-col gap-1.5">
                <label for="add-emails" class="text-sm font-medium">Email addresses</label>
                <Textarea
                    id="add-emails"
                    v-model="addEmails"
                    rows="6"
                    placeholder="One per line, or separated by commas"
                    class="font-mono text-sm"
                />
                <div class="flex items-center justify-between text-xs text-muted">
                    <span>{{ addCount }} addresses found</span>
                    <FileUpload mode="basic" accept=".csv" choose-label="Upload CSV" :auto="false" class="p-button-sm" />
                </div>
            </div>
            <div class="flex flex-col gap-1.5">
                <label for="add-note" class="text-sm font-medium">Note</label>
                <InputText id="add-note" v-model="addNote" placeholder="Why these addresses are being suppressed" />
            </div>
            <p class="text-xs text-muted">
                They are added with the reason Manual and sent to outgoing webhooks as suppression.added.
            </p>
        </div>
        <template #footer>
            <Button label="Cancel" severity="secondary" text @click="addOpen = false" />
            <Button :label="`Add ${addCount} addresses`" :disabled="addCount === 0" @click="addOpen = false" />
        </template>
    </Dialog>

    <Dialog v-model:visible="removeOpen" modal header="Remove from suppression list" class="w-full max-w-lg">
        <div class="flex flex-col gap-4">
            <p class="text-sm">
                {{ selected.length }} addresses will be able to receive email again. The removal and your note are
                kept in each address's history and sent to outgoing webhooks as suppression.removed.
            </p>
            <div class="flex flex-col gap-1.5">
                <label for="remove-note" class="text-sm font-medium">Note (required)</label>
                <Textarea id="remove-note" v-model="removeNote" rows="3" placeholder="Why these are being removed" />
            </div>
        </div>
        <template #footer>
            <Button label="Cancel" severity="secondary" text @click="removeOpen = false" />
            <Button
                :label="`Remove ${selected.length} addresses`"
                severity="danger"
                :disabled="!removeNote.trim()"
                @click="removeOpen = false"
            />
        </template>
    </Dialog>
</template>
