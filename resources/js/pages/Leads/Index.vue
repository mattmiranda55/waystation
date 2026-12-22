<script setup lang="ts">
import type { DropdownMenuItem, FormError, SelectMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useIsAdmin } from '@/lib/roles';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated } from '@/types';

type Status = 'new' | 'qualified' | 'rejected';
type SourceKind = 'form' | 'api';

interface Option {
    id: number;
    name: string;
}

type Routing =
    | { kind: 'rule'; rule: { id: number | null; name: string } }
    | { kind: 'fallback' }
    | { kind: 'existing_owner' }
    | { kind: 'reassigned'; by: string };

interface Lead {
    id: number;
    contact: { id: number; name: string; email: string; company: Option | null; existing: boolean };
    source: { value: string; id: number; name: string; kind: SourceKind };
    owner: Option | null;
    routing: Routing;
    fields: { label: string; value: string }[];
    received_at: string;
    rejection: { reason: string; note: string | null } | null;
    editable: boolean;
}

const props = defineProps<{
    filters: { status: Status; search: string; sources: string[]; owners: number[]; sort: string };
    counts: Record<Status, number>;
    sources: { value: string; label: string; kind: SourceKind }[];
    owners: (Option & { team: string | null })[];
    rejectReasons: string[];
    exportColumns: ExportColumn[];
    leads: Paginated & { data: Lead[] };
}>();

const toast = useToast();
const isAdmin = useIsAdmin();

const status = ref(props.filters.status);
const search = ref(props.filters.search);
const selectedSources = ref(props.filters.sources);
const selectedOwners = ref(props.filters.owners);

const { page, perPage, sorting, rowSelection, selectedIds, getRowId } = useServerTable({
    url: () => '/leads',
    page: props.leads.page,
    perPage: props.leads.per_page,
    sort: props.filters.sort,
    search,
    filters: { status, sources: selectedSources, owners: selectedOwners },
});

const filtered = computed(
    () => search.value !== '' || selectedSources.value.length > 0 || selectedOwners.value.length > 0,
);

function clearFilters() {
    search.value = '';
    selectedSources.value = [];
    selectedOwners.value = [];
}

const statusLabels: Record<Status, string> = { new: 'New', qualified: 'Qualified', rejected: 'Rejected' };

const tabs = computed(() =>
    (Object.keys(statusLabels) as Status[]).map((value) => ({
        value,
        label: statusLabels[value],
        badge: { label: formatNumber(props.counts[value]), color: 'neutral' as const, variant: 'subtle' as const },
    })),
);

const sourceItems: SelectMenuItem[][] = [
    [{ type: 'label', label: 'Forms' }, ...props.sources.filter((source) => source.kind === 'form')],
    [{ type: 'label', label: 'API sources' }, ...props.sources.filter((source) => source.kind === 'api')],
];

const ownerItems = props.owners.map((owner) => ({
    value: owner.id,
    label: owner.name,
    description: owner.team ? owner.team : undefined,
}));

const columns: TableColumn<Lead>[] = [
    { id: 'select' },
    { id: 'contact', header: 'Contact' },
    { id: 'source', header: 'Source' },
    { id: 'owner', header: 'Owner' },
    { id: 'fields', header: 'Submitted' },
    { accessorKey: 'received_at', header: 'Received' },
    { id: 'actions', header: '' },
];

function describe(ids: number[]) {
    if (ids.length > 1) {
        return plural(ids.length, 'lead');
    }

    const lead = props.leads.data.find((item) => item.id === ids[0]);
    if (!lead) {
        throw new Error(`Unknown lead ${ids[0]}`);
    }

    return lead.contact.name;
}

const visit = { preserveScroll: true };

function showError(errors: Record<string, string>) {
    toast.add({ title: Object.values(errors)[0], color: 'error' });
}

function setStatus(ids: number[], next: Status, title: string, extra: { reason?: string; note?: string } = {}) {
    const previous = status.value;
    // One request sets one reason, so undo is offered when the leads were rejected for the same one.
    const rejections = props.leads.data.filter((lead) => ids.includes(lead.id)).map((lead) => lead.rejection);
    const restorable = rejections.every(
        (rejection) => rejection?.reason === rejections[0]?.reason && rejection?.note === rejections[0]?.note,
    );
    const undo = {
        label: 'Undo',
        color: 'neutral' as const,
        variant: 'outline' as const,
        onClick: () =>
            router.patch(
                '/lead-status',
                { leads: ids, status: previous, ...rejections[0] },
                { ...visit, onError: showError },
            ),
    };
    router.patch(
        '/lead-status',
        { leads: ids, status: next, ...extra },
        {
            ...visit,
            onError: showError,
            onSuccess: () => {
                rowSelection.value = {};
                toast.add({
                    title,
                    description: extra.reason,
                    color: 'success',
                    icon: 'i-lucide-check',
                    actions: restorable ? [undo] : [],
                });
            },
        },
    );
}

function qualify(ids: number[]) {
    setStatus(ids, 'qualified', `Qualified ${describe(ids)}`);
}

function moveToNew(ids: number[]) {
    setStatus(ids, 'new', `Moved ${describe(ids)} back to New`);
}

const rejectOpen = ref(false);
const rejectIds = ref<number[]>([]);
const rejectLabel = ref('');
const rejectForm = ref({ reason: undefined as string | undefined, note: '' });

function openReject(ids: number[]) {
    rejectIds.value = [...ids];
    rejectLabel.value = describe(ids);
    rejectForm.value = { reason: undefined, note: '' };
    rejectOpen.value = true;
}

function validateReject(state: typeof rejectForm.value): FormError[] {
    if (state.reason === undefined) {
        return [{ name: 'reason', message: 'Choose a reason.' }];
    }
    if (state.reason === 'Other' && !state.note.trim()) {
        return [{ name: 'note', message: 'Add a note when the reason is Other.' }];
    }

    return [];
}

function reject() {
    rejectOpen.value = false;
    setStatus(rejectIds.value, 'rejected', `Rejected ${rejectLabel.value}`, {
        reason: rejectForm.value.reason,
        note: rejectForm.value.note,
    });
}

const reassignOpen = ref(false);
const reassignIds = ref<number[]>([]);
const reassignLabel = ref('');
const targetOwner = ref<number>();

function openReassign(ids: number[]) {
    reassignIds.value = [...ids];
    reassignLabel.value = describe(ids);
    targetOwner.value = undefined;
    reassignOpen.value = true;
}

function reassign() {
    router.patch(
        '/lead-owner',
        { leads: reassignIds.value, owner_id: targetOwner.value },
        {
            ...visit,
            onSuccess: () => {
                reassignOpen.value = false;
                rowSelection.value = {};
            },
            onError: showError,
        },
    );
}

function rowActions(lead: Lead): DropdownMenuItem[][] {
    const items: DropdownMenuItem[] = [
        { label: 'Reassign', icon: 'i-lucide-user-round-cog', onSelect: () => openReassign([lead.id]) },
    ];
    if (status.value !== 'new') {
        items.push({ label: 'Move back to New', icon: 'i-lucide-undo-2', onSelect: () => moveToNew([lead.id]) });
    }
    if (status.value === 'rejected') {
        return [items];
    }

    return [items, [{ label: 'Reject', icon: 'i-lucide-ban', color: 'error', onSelect: () => openReject([lead.id]) }]];
}

const exportOpen = ref(false);

const emptyText: Record<Status, string> = {
    new: 'No new leads. Submissions from forms and API sources show up here.',
    qualified: 'No qualified leads yet. Leads you qualify show up here.',
    rejected: 'No rejected leads.',
};
</script>

<template>
    <Head title="Leads" />

    <PageHeader title="Leads" :description="plural(counts.new, 'new lead')">
        <template #actions>
            <UButton
                v-if="isAdmin"
                label="Lead routing"
                icon="i-lucide-split"
                color="neutral"
                variant="outline"
                to="/settings/lead-routing"
            />
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UTabs
            v-model="status"
            :items="tabs"
            :content="false"
            variant="link"
            size="sm"
            class="max-w-full items-start overflow-x-auto [scrollbar-width:none]"
            :ui="{ list: 'w-max min-w-full' }"
        />

        <div class="flex flex-wrap items-center gap-2">
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name, email or company…"
                aria-label="Search leads"
                class="w-full sm:w-72"
            />
            <USelectMenu
                v-model="selectedSources"
                :items="sourceItems"
                value-key="value"
                multiple
                placeholder="Source"
                aria-label="Filter by source"
                class="w-44"
            />
            <USelectMenu
                v-model="selectedOwners"
                :items="ownerItems"
                value-key="value"
                multiple
                placeholder="Owner"
                aria-label="Filter by owner"
                class="w-40"
            />
            <UButton
                v-if="filtered"
                label="Clear filters"
                icon="i-lucide-x"
                color="neutral"
                variant="ghost"
                size="sm"
                @click="clearFilters"
            />
        </div>

        <div
            v-if="selectedIds.length"
            class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
        >
            <span>{{ selectedIds.length }} selected</span>
            <div class="flex flex-wrap gap-1">
                <UButton
                    v-if="status !== 'qualified'"
                    label="Qualify"
                    icon="i-lucide-check"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="qualify(selectedIds)"
                />
                <UButton
                    v-if="status !== 'rejected'"
                    label="Reject"
                    icon="i-lucide-ban"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="openReject(selectedIds)"
                />
                <UButton
                    v-if="status !== 'new'"
                    label="Move back to New"
                    icon="i-lucide-undo-2"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="moveToNew(selectedIds)"
                />
                <UButton
                    label="Reassign"
                    icon="i-lucide-user-round-cog"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="openReassign(selectedIds)"
                />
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
                :data="leads.data"
                :columns="columns"
                :get-row-id="getRowId"
                :sorting-options="{ manualSorting: true }"
                :row-selection-options="{ enableRowSelection: (row) => row.original.editable }"
                :ui="{ td: 'py-2.5 align-top' }"
            >
                <template #select-header="{ table }">
                    <UCheckbox
                        :model-value="
                            table.getIsSomePageRowsSelected() ? 'indeterminate' : table.getIsAllPageRowsSelected()
                        "
                        aria-label="Select all leads on this page"
                        @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                    />
                </template>
                <template #select-cell="{ row }">
                    <UCheckbox
                        :model-value="row.getIsSelected()"
                        :aria-label="`Select ${row.original.contact.name}`"
                        :disabled="!row.original.editable"
                        class="mt-1.5"
                        @update:model-value="(value) => row.toggleSelected(!!value)"
                    />
                </template>
                <template #received_at-header="{ column }">
                    <SortHeader :column="column" label="Received" />
                </template>

                <template #contact-cell="{ row }">
                    <div class="flex items-start gap-3">
                        <UAvatar :alt="row.original.contact.name" size="sm" class="mt-0.5 bg-primary/10 text-primary" />
                        <span class="min-w-0">
                            <span class="flex flex-wrap items-center gap-1.5">
                                <Link
                                    :href="`/contacts/${row.original.contact.id}`"
                                    class="font-medium text-highlighted hover:underline"
                                >
                                    {{ row.original.contact.name }}
                                </Link>
                                <UBadge
                                    v-if="row.original.contact.existing"
                                    label="Existing contact"
                                    color="neutral"
                                    variant="outline"
                                    size="sm"
                                />
                            </span>
                            <span class="block font-mono text-xs text-muted" translate="no">
                                {{ row.original.contact.email }}
                            </span>
                            <Link
                                v-if="row.original.contact.company"
                                :href="`/companies/${row.original.contact.company.id}`"
                                class="text-xs text-muted hover:text-highlighted hover:underline"
                            >
                                {{ row.original.contact.company.name }}
                            </Link>
                        </span>
                    </div>
                </template>
                <template #source-cell="{ row }">
                    <span class="flex items-center gap-2 whitespace-nowrap">
                        <UIcon
                            :name="row.original.source.kind === 'form' ? 'i-lucide-file-text' : 'i-lucide-plug'"
                            class="size-4 shrink-0 text-muted"
                        />
                        <Link
                            v-if="row.original.source.kind === 'form' || isAdmin"
                            :href="
                                row.original.source.kind === 'form'
                                    ? `/forms/${row.original.source.id}`
                                    : '/settings/lead-routing'
                            "
                            class="text-highlighted hover:underline"
                        >
                            {{ row.original.source.name }}
                        </Link>
                        <span v-else class="text-highlighted">{{ row.original.source.name }}</span>
                    </span>
                    <span class="block pl-6 text-xs text-muted">
                        {{ row.original.source.kind === 'form' ? 'Form' : 'API' }}
                    </span>
                </template>
                <template #owner-cell="{ row }">
                    <span v-if="row.original.owner" class="flex items-center gap-2 whitespace-nowrap">
                        <UAvatar :alt="row.original.owner.name" size="2xs" />
                        {{ row.original.owner.name }}
                    </span>
                    <span v-else class="whitespace-nowrap text-muted">Unowned</span>
                    <span class="mt-0.5 block pl-6 text-xs whitespace-nowrap text-muted">
                        <Link
                            v-if="row.original.routing.kind === 'rule' && isAdmin"
                            href="/settings/lead-routing"
                            class="hover:text-highlighted hover:underline"
                        >
                            Rule: {{ row.original.routing.rule.name }}
                        </Link>
                        <template v-else-if="row.original.routing.kind === 'rule'">
                            Rule: {{ row.original.routing.rule.name }}
                        </template>
                        <template v-else-if="row.original.routing.kind === 'fallback'">No rule matched</template>
                        <template v-else-if="row.original.routing.kind === 'existing_owner'">Existing owner</template>
                        <template v-else>Reassigned by {{ row.original.routing.by }}</template>
                    </span>
                </template>
                <template #fields-cell="{ row }">
                    <p v-if="row.original.rejection" class="mb-1 max-w-72 text-xs whitespace-normal text-default">
                        Rejected: {{ row.original.rejection.reason
                        }}<template v-if="row.original.rejection.note">, {{ row.original.rejection.note }}</template>
                    </p>
                    <dl class="max-w-72 text-xs">
                        <div v-for="field in row.original.fields.slice(0, 2)" :key="field.label" class="flex gap-1.5">
                            <dt class="shrink-0 text-muted">{{ field.label }}</dt>
                            <dd class="min-w-0 truncate text-default">{{ field.value }}</dd>
                        </div>
                    </dl>
                    <UPopover v-if="row.original.fields.length > 2" :content="{ align: 'start' }">
                        <UButton
                            :label="`All ${row.original.fields.length} fields`"
                            color="neutral"
                            variant="link"
                            size="xs"
                            class="p-0"
                        />
                        <template #content>
                            <dl class="grid max-w-80 grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1.5 p-3 text-sm">
                                <template v-for="field in row.original.fields" :key="field.label">
                                    <dt class="text-muted">{{ field.label }}</dt>
                                    <dd class="break-words text-highlighted">{{ field.value }}</dd>
                                </template>
                            </dl>
                        </template>
                    </UPopover>
                </template>
                <template #received_at-cell="{ row }">
                    <time :datetime="row.original.received_at" class="whitespace-nowrap text-muted tabular-nums">
                        {{ formatDateTime(row.original.received_at) }}
                    </time>
                </template>
                <template #actions-cell="{ row }">
                    <div v-if="row.original.editable" class="flex items-center justify-end gap-1">
                        <UButton
                            v-if="status !== 'qualified'"
                            label="Qualify"
                            icon="i-lucide-check"
                            color="neutral"
                            variant="outline"
                            size="xs"
                            :aria-label="`Qualify ${row.original.contact.name}`"
                            @click="qualify([row.original.id])"
                        />
                        <UDropdownMenu :items="rowActions(row.original)" :content="{ align: 'end' }">
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                :aria-label="`More actions for ${row.original.contact.name}`"
                            />
                        </UDropdownMenu>
                    </div>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No leads match these filters.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">{{ emptyText[status] }}</p>
                        <UButton
                            v-if="status === 'new'"
                            label="Manage forms"
                            icon="i-lucide-file-text"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            to="/forms"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="leads.total" />
        </div>
    </section>

    <UModal v-model:open="rejectOpen" :title="`Reject ${rejectLabel}`" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="reject-form"
                :state="rejectForm"
                :validate="validateReject"
                :validate-on="[]"
                class="flex flex-col gap-4"
                @submit="reject"
            >
                <p class="text-sm text-muted">
                    A contact created by a rejected lead is hidden from contact lists, segments and sends, and leaves
                    its sequences. Moving the lead back shows it again.
                </p>
                <UFormField label="Reason" name="reason" required>
                    <USelect
                        v-model="rejectForm.reason"
                        :items="rejectReasons"
                        placeholder="Choose a reason"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Note" name="note" :required="rejectForm.reason === 'Other'">
                    <UTextarea v-model="rejectForm.note" :rows="3" class="w-full" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="rejectOpen = false" />
            <UButton
                type="submit"
                form="reject-form"
                color="error"
                :label="rejectIds.length > 1 ? `Reject ${plural(rejectIds.length, 'lead')}` : 'Reject lead'"
            />
        </template>
    </UModal>

    <UModal v-model:open="reassignOpen" :title="`Reassign ${reassignLabel}`" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UFormField label="New owner">
                <USelectMenu
                    v-model="targetOwner"
                    :items="ownerItems"
                    value-key="value"
                    placeholder="Choose an owner"
                    class="w-full"
                />
            </UFormField>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="reassignOpen = false" />
            <UButton
                :label="reassignIds.length > 1 ? `Reassign ${plural(reassignIds.length, 'lead')}` : 'Reassign lead'"
                :disabled="!targetOwner"
                @click="reassign"
            />
        </template>
    </UModal>

    <ExportDialog
        v-model:open="exportOpen"
        url="/leads/export"
        singular="lead"
        :count="leads.total"
        :filtered="filtered"
        :selected="selectedIds"
        :columns="exportColumns"
    />
</template>
