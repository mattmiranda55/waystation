<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, initials, lifecycleStages } from '@/lib/format';
import type { LifecycleStage, Paginated } from '@/types';

interface Contact {
    id: number;
    name: string;
    email: string;
    company: { id: number; name: string } | null;
    lifecycle_stage: LifecycleStage;
    owner: { id: number; name: string } | null;
    tags: string[];
    last_activity: string;
    last_activity_at: string;
    suppressed: boolean;
}

interface Option {
    id: number;
    name: string;
}

const props = defineProps<{
    filters: { search: string; stages: LifecycleStage[]; owners: number[]; tags: string[]; companies: number[] };
    owners: Option[];
    tags: string[];
    companies: Option[];
    lists: Option[];
    stageCounts: { stage: LifecycleStage; count: number }[];
    contacts: Paginated & { data: Contact[] };
}>();

const search = ref(props.filters.search);
const selectedStages = ref(props.filters.stages);
const selectedOwners = ref(props.filters.owners);
const selectedTags = ref(props.filters.tags);
const selectedCompanies = ref(props.filters.companies);
const page = ref(props.contacts.page);
const sorting = ref([{ id: 'last_activity_at', desc: true }]);
const rowSelection = ref<Record<string, boolean>>({});
const selectedCount = computed(() => Object.values(rowSelection.value).filter(Boolean).length);

const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

const columns: TableColumn<Contact>[] = [
    { id: 'select' },
    { accessorKey: 'name', header: 'Name' },
    { id: 'company', header: 'Company' },
    { accessorKey: 'lifecycle_stage', header: 'Lifecycle stage' },
    { id: 'owner', header: 'Owner' },
    { id: 'tags', header: 'Tags' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];

function toggleStage(stage: LifecycleStage | null) {
    selectedStages.value = stage === null ? [] : [stage];
}

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([selectedStages, selectedOwners, selectedTags, selectedCompanies, page, sorting], applyFilters, { deep: true });

function applyFilters() {
    const sort = sorting.value.map((column) => (column.desc ? `-${column.id}` : column.id)).join(',');
    const query = {
        search: search.value,
        stages: selectedStages.value,
        owners: selectedOwners.value,
        tags: selectedTags.value,
        companies: selectedCompanies.value,
        page: page.value,
        sort,
    };

    router.get('/contacts', query, { preserveState: true, replace: true });
}

const listOpen = ref(false);
const targetList = ref<number>();

const newOpen = ref(false);
const newContact = ref({ name: '', email: '', owner: 1, stage: 'lead' });
const newDomain = computed(() => newContact.value.email.split('@')[1]);
</script>

<template>
    <Head title="Contacts" />

    <PageHeader
        title="Contacts"
        :description="`${formatNumber(contacts.total)} contacts. No limit on how many you keep.`"
    >
        <template #actions>
            <UButton label="Import" icon="i-lucide-upload" color="neutral" variant="outline" to="/imports" />
            <UButton label="Export CSV" icon="i-lucide-download" color="neutral" variant="outline" />
            <UButton label="New contact" icon="i-lucide-plus" @click="newOpen = true" />
        </template>
    </PageHeader>

    <div class="flex flex-wrap gap-1.5">
        <UButton
            :label="`All ${formatNumber(contacts.total)}`"
            size="sm"
            :color="selectedStages.length ? 'neutral' : 'primary'"
            :variant="selectedStages.length ? 'ghost' : 'soft'"
            @click="toggleStage(null)"
        />
        <UButton
            v-for="row in stageCounts"
            :key="row.stage"
            size="sm"
            :color="selectedStages.includes(row.stage) ? 'primary' : 'neutral'"
            :variant="selectedStages.includes(row.stage) ? 'soft' : 'ghost'"
            @click="toggleStage(row.stage)"
        >
            {{ lifecycleStages[row.stage].label }}
            <span class="font-mono text-xs text-muted">{{ formatNumber(row.count) }}</span>
        </UButton>
    </div>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-2">
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name, email or company"
                class="w-full sm:w-72"
            />
            <USelectMenu
                v-model="selectedStages"
                :items="stageOptions"
                value-key="value"
                multiple
                placeholder="Lifecycle stage"
                :search-input="false"
                class="w-44"
            />
            <USelectMenu
                v-model="selectedOwners"
                :items="owners"
                value-key="id"
                label-key="name"
                multiple
                placeholder="Owner"
                class="w-40"
            />
            <USelectMenu v-model="selectedTags" :items="tags" multiple placeholder="Tag" class="w-36" />
            <USelectMenu
                v-model="selectedCompanies"
                :items="companies"
                value-key="id"
                label-key="name"
                multiple
                placeholder="Company"
                class="w-40"
            />
        </div>

        <div
            v-if="selectedCount"
            class="flex items-center justify-between rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
        >
            <span>{{ selectedCount }} selected</span>
            <div class="flex gap-1">
                <UButton
                    label="Add to list"
                    icon="i-lucide-list-plus"
                    color="primary"
                    variant="ghost"
                    size="sm"
                    @click="listOpen = true"
                />
                <UButton
                    label="Change owner"
                    icon="i-lucide-user-round-cog"
                    color="primary"
                    variant="ghost"
                    size="sm"
                />
            </div>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:row-selection="rowSelection"
                v-model:sorting="sorting"
                :data="contacts.data"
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
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #lifecycle_stage-header="{ column }">
                    <SortHeader :column="column" label="Lifecycle stage" />
                </template>
                <template #last_activity_at-header="{ column }">
                    <SortHeader :column="column" label="Last activity" />
                </template>

                <template #name-cell="{ row }">
                    <Link :href="`/contacts/${row.original.id}`" class="group flex items-center gap-3">
                        <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                        <span class="min-w-0">
                            <span class="flex items-center gap-1.5 font-medium text-highlighted group-hover:underline">
                                {{ row.original.name }}
                                <UTooltip v-if="row.original.suppressed" text="Suppressed: no email is sent">
                                    <UIcon name="i-lucide-shield-ban" class="size-3.5 text-error" />
                                </UTooltip>
                            </span>
                            <span class="block font-mono text-xs text-muted">{{ row.original.email }}</span>
                        </span>
                    </Link>
                </template>
                <template #company-cell="{ row }">
                    <Link
                        v-if="row.original.company"
                        :href="`/companies/${row.original.company.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.company.name }}
                    </Link>
                    <span v-else class="text-dimmed">None</span>
                </template>
                <template #lifecycle_stage-cell="{ row }">
                    <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                        {{ lifecycleStages[row.original.lifecycle_stage].label }}
                    </StatusBadge>
                </template>
                <template #owner-cell="{ row }">
                    <span v-if="row.original.owner" class="flex items-center gap-2">
                        <span
                            class="grid size-5 place-items-center rounded-full bg-elevated text-[10px] font-semibold text-muted"
                        >
                            {{ initials(row.original.owner.name) }}
                        </span>
                        {{ row.original.owner.name }}
                    </span>
                    <span v-else class="text-dimmed">Unassigned</span>
                </template>
                <template #tags-cell="{ row }">
                    <div class="flex gap-1">
                        <UBadge
                            v-for="tag in row.original.tags"
                            :key="tag"
                            :label="tag"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                    </div>
                </template>
                <template #last_activity_at-cell="{ row }">
                    <div class="max-w-60">
                        <div class="truncate text-sm">{{ row.original.last_activity }}</div>
                        <div class="text-xs text-muted tabular-nums">
                            {{ formatDateTime(row.original.last_activity_at) }}
                        </div>
                    </div>
                </template>
            </UTable>
            <div class="flex items-center justify-between border-t border-default px-4 py-2.5 text-sm text-muted">
                <span>
                    {{ formatNumber((page - 1) * contacts.per_page + 1) }} to
                    {{ formatNumber(Math.min(page * contacts.per_page, contacts.total)) }} of
                    {{ formatNumber(contacts.total) }}
                </span>
                <UPagination
                    v-model:page="page"
                    :total="contacts.total"
                    :items-per-page="contacts.per_page"
                    size="sm"
                />
            </div>
        </div>
    </section>

    <UModal v-model:open="listOpen" title="Add to list" :description="`${selectedCount} contacts selected`">
        <template #body>
            <UFormField label="Static list">
                <USelect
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
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="listOpen = false" />
                <UButton :label="`Add ${selectedCount} contacts`" :disabled="!targetList" @click="listOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="newOpen" title="New contact">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Email" required>
                    <UInput v-model="newContact.email" type="email" placeholder="name@company.com" class="w-full" />
                </UFormField>
                <UFormField label="Name">
                    <UInput v-model="newContact.name" class="w-full" />
                </UFormField>
                <div class="grid grid-cols-2 gap-4">
                    <UFormField label="Owner">
                        <USelect
                            v-model="newContact.owner"
                            :items="owners"
                            value-key="id"
                            label-key="name"
                            class="w-full"
                        />
                    </UFormField>
                    <UFormField label="Lifecycle stage">
                        <USelect v-model="newContact.stage" :items="stageOptions" value-key="value" class="w-full" />
                    </UFormField>
                </div>
                <p v-if="newDomain" class="text-xs text-muted">
                    The contact is linked to the company with the domain {{ newDomain }}, if one exists.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="newOpen = false" />
                <UButton label="Create contact" :disabled="!newContact.email.includes('@')" @click="newOpen = false" />
            </div>
        </template>
    </UModal>
</template>
