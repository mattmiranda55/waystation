<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, router, useForm, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import SuppressedIcon from '@/components/SuppressedIcon.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, lifecycleStages, plural } from '@/lib/format';
import { useIsAdmin } from '@/lib/roles';
import { useServerTable } from '@/lib/serverTable';
import type { LifecycleStage, Paginated } from '@/types';

interface Contact {
    id: number;
    name: string;
    email: string;
    company: { id: number; name: string } | null;
    lifecycle_stage: LifecycleStage;
    owner: { id: number; name: string } | null;
    tags: string[];
    last_activity: string | null;
    last_activity_at: string | null;
    suppressed: boolean;
    can_edit: boolean;
}

interface Option {
    id: number;
    name: string;
}

const props = defineProps<{
    filters: {
        search: string;
        stage: LifecycleStage | '';
        owners: number[];
        tags: string[];
        companies: number[];
        sort: string;
    };
    owners: Option[];
    tags: string[];
    companies?: Option[];
    filterCompanies: Option[];
    lists: Option[];
    exportColumns: ExportColumn[];
    stageCounts: { stage: LifecycleStage; count: number }[];
    contacts: Paginated & { data: Contact[] };
}>();

const toast = useToast();
const user = usePage().props.auth.user;

const allCount = computed(() => props.stageCounts.reduce((sum, row) => sum + row.count, 0));

const search = ref(props.filters.search);
const stage = ref(props.filters.stage);
const selectedOwners = ref(props.filters.owners);
const selectedTags = ref(props.filters.tags);
const selectedCompanies = ref(props.filters.companies);

const { page, perPage, sorting, rowSelection, selectedIds, getRowId } = useServerTable({
    url: () => '/contacts',
    page: props.contacts.page,
    perPage: props.contacts.per_page,
    sort: props.filters.sort,
    search,
    filters: {
        stage,
        owners: selectedOwners,
        tags: selectedTags,
        companies: selectedCompanies,
    },
});

const loadingCompanies = ref(false);

function loadCompanies() {
    if (!props.companies) {
        router.reload({
            only: ['companies'],
            onStart: () => (loadingCompanies.value = true),
            onFinish: () => (loadingCompanies.value = false),
        });
    }
}

const filtered = computed(
    () =>
        search.value !== '' ||
        stage.value !== '' ||
        selectedOwners.value.length > 0 ||
        selectedTags.value.length > 0 ||
        selectedCompanies.value.length > 0,
);

function clearFilters() {
    search.value = '';
    stage.value = '';
    selectedOwners.value = [];
    selectedTags.value = [];
    selectedCompanies.value = [];
}

const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

const isAdmin = useIsAdmin();

const columns: TableColumn<Contact>[] = [
    { id: 'select' },
    { accessorKey: 'name', header: 'Name' },
    { id: 'company', header: 'Company' },
    { accessorKey: 'lifecycle_stage', header: 'Lifecycle stage' },
    { id: 'owner', header: 'Owner' },
    { id: 'tags', header: 'Tags' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];

const exportOpen = ref(false);

const listOpen = ref(false);
const targetList = ref<number>();

const addingToList = ref(false);

function addToList() {
    router.post(
        `/lists/${targetList.value}/members`,
        { contacts: selectedIds.value },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (addingToList.value = true),
            onFinish: () => (addingToList.value = false),
            onSuccess: () => {
                listOpen.value = false;
                rowSelection.value = {};
                targetList.value = undefined;
            },
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

const editableIds = computed(() =>
    props.contacts.data
        .filter((contact) => contact.can_edit && selectedIds.value.includes(contact.id))
        .map((contact) => contact.id),
);

const ownerOpen = ref(false);
const targetOwner = ref<number>();

const changingOwner = ref(false);

function changeOwner() {
    router.patch(
        '/contact-owner',
        { contacts: editableIds.value, owner_id: targetOwner.value },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (changingOwner.value = true),
            onFinish: () => (changingOwner.value = false),
            onSuccess: () => {
                ownerOpen.value = false;
                rowSelection.value = {};
                targetOwner.value = undefined;
            },
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

const newOpen = ref(false);
const newContact = useForm({
    email: '',
    name: '',
    owner_id: user ? user.id : undefined,
    lifecycle_stage: 'lead',
});

function validateContact(): FormError[] {
    if (!newContact.email) {
        return [{ name: 'email', message: 'Enter an email address.' }];
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(newContact.email)) {
        return [
            {
                name: 'email',
                message: 'Enter a full email address, like name@company.com.',
            },
        ];
    }
    return [];
}

function createContact() {
    newContact.post('/contacts');
}
</script>

<template>
    <Head title="Contacts" />

    <PageHeader title="Contacts" :description="plural(contacts.total, 'contact')">
        <template #actions>
            <UButton
                v-if="isAdmin"
                label="Import"
                icon="i-lucide-upload"
                color="neutral"
                variant="outline"
                to="/settings/imports"
            />
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
            <UButton label="New contact" icon="i-lucide-plus" @click="newOpen = true" />
        </template>
    </PageHeader>

    <div class="flex flex-wrap gap-1.5" role="group" aria-label="Filter by lifecycle stage">
        <UButton
            size="sm"
            :color="stage === '' ? 'primary' : 'neutral'"
            :variant="stage === '' ? 'soft' : 'ghost'"
            :aria-pressed="stage === ''"
            @click="stage = ''"
        >
            All
            <span class="text-xs text-muted tabular-nums">{{ formatNumber(allCount) }}</span>
        </UButton>
        <UButton
            v-for="row in stageCounts"
            :key="row.stage"
            size="sm"
            :color="stage === row.stage ? 'primary' : 'neutral'"
            :variant="stage === row.stage ? 'soft' : 'ghost'"
            :aria-pressed="stage === row.stage"
            @click="stage = row.stage"
        >
            {{ lifecycleStages[row.stage].label }}
            <span class="text-xs text-muted tabular-nums">{{ formatNumber(row.count) }}</span>
        </UButton>
    </div>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-2">
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name, email or company…"
                aria-label="Search contacts"
                class="w-full sm:w-72"
            />
            <USelectMenu
                v-model="selectedOwners"
                :items="owners"
                value-key="id"
                label-key="name"
                multiple
                placeholder="Owner"
                aria-label="Filter by owner"
                class="w-40"
            />
            <USelectMenu
                v-model="selectedTags"
                :items="tags"
                multiple
                placeholder="Tag"
                aria-label="Filter by tag"
                class="w-36"
            />
            <USelectMenu
                v-model="selectedCompanies"
                :items="companies ?? filterCompanies"
                :loading="loadingCompanies"
                @update:open="loadCompanies"
                value-key="id"
                label-key="name"
                multiple
                placeholder="Company"
                aria-label="Filter by company"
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
                    v-if="lists.length"
                    label="Add to list"
                    icon="i-lucide-list-plus"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="listOpen = true"
                />
                <UButton
                    v-if="editableIds.length"
                    label="Change owner"
                    icon="i-lucide-user-round-cog"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="ownerOpen = true"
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
                :data="contacts.data"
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
                        aria-label="Select all contacts on this page"
                        @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                    />
                </template>
                <template #select-cell="{ row }">
                    <UCheckbox
                        :model-value="row.getIsSelected()"
                        :aria-label="`Select ${row.original.name}`"
                        @update:model-value="(value) => row.toggleSelected(!!value)"
                    />
                </template>
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #lifecycle_stage-header="{ column }">
                    <SortHeader :column="column" label="Lifecycle stage" />
                </template>
                <template #last_activity_at-header="{ column }">
                    <SortHeader :column="column" label="Last activity" />
                </template>

                <template #name-cell="{ row }">
                    <div class="flex items-center gap-3">
                        <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                        <span class="min-w-0">
                            <span class="flex items-center gap-1.5">
                                <Link
                                    :href="`/contacts/${row.original.id}`"
                                    class="font-medium text-highlighted hover:underline"
                                >
                                    {{ row.original.name }}
                                </Link>
                                <SuppressedIcon v-if="row.original.suppressed" />
                            </span>
                            <span class="block font-mono text-xs text-muted" translate="no">
                                {{ row.original.email }}
                            </span>
                        </span>
                    </div>
                </template>
                <template #company-cell="{ row }">
                    <Link
                        v-if="row.original.company"
                        :href="`/companies/${row.original.company.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.company.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #lifecycle_stage-cell="{ row }">
                    <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                        {{ lifecycleStages[row.original.lifecycle_stage].label }}
                    </StatusBadge>
                </template>
                <template #owner-cell="{ row }">
                    <span v-if="row.original.owner" class="flex items-center gap-2">
                        <UAvatar :alt="row.original.owner.name" size="2xs" />
                        {{ row.original.owner.name }}
                    </span>
                    <span v-else class="text-muted">Unassigned</span>
                </template>
                <template #tags-cell="{ row }">
                    <div class="flex gap-1">
                        <UBadge
                            v-for="tag in row.original.tags.slice(0, 2)"
                            :key="tag"
                            :label="tag"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                        <UTooltip v-if="row.original.tags.length > 2" :text="row.original.tags.slice(2).join(', ')">
                            <UBadge
                                :label="`+${row.original.tags.length - 2}`"
                                color="neutral"
                                variant="soft"
                                size="sm"
                                tabindex="0"
                                :aria-label="`${row.original.tags.length - 2} more tags: ${row.original.tags.slice(2).join(', ')}`"
                            />
                        </UTooltip>
                    </div>
                </template>
                <template #last_activity_at-cell="{ row }">
                    <span v-if="!row.original.last_activity_at" class="text-muted">None</span>
                    <div v-else class="max-w-60">
                        <div class="truncate text-sm">{{ row.original.last_activity }}</div>
                        <time :datetime="row.original.last_activity_at" class="text-xs text-muted tabular-nums">
                            {{ formatDateTime(row.original.last_activity_at) }}
                        </time>
                    </div>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No contacts match these filters.</p>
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
                            {{
                                isAdmin
                                    ? 'No contacts yet. Add one or import a file.'
                                    : 'No contacts yet. Add one to get started.'
                            }}
                        </p>
                        <div class="flex gap-2">
                            <UButton label="New contact" icon="i-lucide-plus" size="sm" @click="newOpen = true" />
                            <UButton
                                v-if="isAdmin"
                                label="Import"
                                icon="i-lucide-upload"
                                color="neutral"
                                variant="outline"
                                size="sm"
                                to="/settings/imports"
                            />
                        </div>
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="contacts.total" />
        </div>
    </section>

    <UModal
        v-model:open="listOpen"
        title="Add to list"
        :description="`${plural(selectedIds.length, 'contact')} selected`"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UFormField label="Static list">
                <USelectMenu
                    v-model="targetList"
                    :items="lists"
                    value-key="id"
                    label-key="name"
                    placeholder="Choose a list"
                    class="w-full"
                />
            </UFormField>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="listOpen = false" />
            <UButton
                :label="`Add ${plural(selectedIds.length, 'contact')}`"
                :disabled="!targetList"
                :loading="addingToList"
                @click="addToList"
            />
        </template>
    </UModal>

    <UModal
        v-model:open="ownerOpen"
        title="Change owner"
        :description="
            editableIds.length === selectedIds.length
                ? `${plural(selectedIds.length, 'contact')} selected`
                : `Changes ${formatNumber(editableIds.length)} of ${plural(selectedIds.length, 'selected contact')}. The rest belong to people outside your team.`
        "
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UFormField label="New owner">
                <USelectMenu
                    v-model="targetOwner"
                    :items="owners"
                    value-key="id"
                    label-key="name"
                    placeholder="Choose an owner"
                    class="w-full"
                />
            </UFormField>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="ownerOpen = false" />
            <UButton label="Change owner" :disabled="!targetOwner" :loading="changingOwner" @click="changeOwner" />
        </template>
    </UModal>

    <ExportDialog
        v-model:open="exportOpen"
        url="/contacts/export"
        singular="contact"
        :count="contacts.total"
        :filtered="filtered"
        :selected="selectedIds"
        :columns="exportColumns"
    />

    <UModal v-model:open="newOpen" title="New contact" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="new-contact"
                :state="newContact"
                :validate="validateContact"
                class="flex flex-col gap-4"
                @submit="createContact"
            >
                <UFormField label="Email" name="email" required :error="newContact.errors.email">
                    <UInput
                        v-model="newContact.email"
                        type="email"
                        name="email"
                        autocomplete="off"
                        spellcheck="false"
                        placeholder="name@company.com"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Name" name="name" :error="newContact.errors.name">
                    <UInput v-model="newContact.name" name="name" autocomplete="off" class="w-full" />
                </UFormField>
                <div class="grid grid-cols-2 gap-4">
                    <UFormField label="Owner" name="owner_id" :error="newContact.errors.owner_id">
                        <USelect
                            v-model="newContact.owner_id"
                            :items="owners"
                            value-key="id"
                            label-key="name"
                            class="w-full"
                        />
                    </UFormField>
                    <UFormField label="Lifecycle stage" name="lifecycle_stage">
                        <USelect
                            v-model="newContact.lifecycle_stage"
                            :items="stageOptions"
                            value-key="value"
                            class="w-full"
                        />
                    </UFormField>
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="newOpen = false" />
            <UButton type="submit" form="new-contact" label="Create contact" :loading="newContact.processing" />
        </template>
    </UModal>
</template>
