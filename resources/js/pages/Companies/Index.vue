<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import { formatDateTime, formatNumber } from '@/lib/format';
import type { Paginated } from '@/types';

interface Company {
    id: number;
    name: string;
    domain: string;
    contacts_count: number;
    owner: { id: number; name: string } | null;
    industry: string;
    last_activity_at: string;
}

const props = defineProps<{
    filters: { search: string };
    companies: Paginated & { data: Company[] };
}>();

const search = ref(props.filters.search);
const page = ref(props.companies.page);
const sorting = ref([{ id: 'name', desc: false }]);

const columns: TableColumn<Company>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'domain', header: 'Domain' },
    { accessorKey: 'industry', header: 'Industry' },
    { accessorKey: 'contacts_count', header: 'Contacts' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([page, sorting], applyFilters, { deep: true });

function applyFilters() {
    const sort = sorting.value.map((column) => (column.desc ? `-${column.id}` : column.id)).join(',');

    router.get('/companies', { search: search.value, page: page.value, sort }, { preserveState: true, replace: true });
}

const newOpen = ref(false);
const newCompany = ref({ name: '', domain: '' });
</script>

<template>
    <Head title="Companies" />

    <PageHeader
        title="Companies"
        :description="`${formatNumber(companies.total)} companies. Contacts are linked by email domain.`"
    >
        <template #actions>
            <UButton label="Export CSV" icon="i-lucide-download" color="neutral" variant="outline" />
            <UButton label="New company" icon="i-lucide-plus" @click="newOpen = true" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UInput v-model="search" icon="i-lucide-search" placeholder="Search name or domain" class="w-full sm:w-72" />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="companies.data"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #contacts_count-header="{ column }"
                    ><SortHeader :column="column" label="Contacts"
                /></template>
                <template #last_activity_at-header="{ column }">
                    <SortHeader :column="column" label="Last activity" />
                </template>

                <template #name-cell="{ row }">
                    <Link :href="`/companies/${row.original.id}`" class="group flex items-center gap-3">
                        <UAvatar :alt="row.original.name" size="sm" class="rounded-md bg-elevated text-muted" />
                        <span class="font-medium text-highlighted group-hover:underline">{{ row.original.name }}</span>
                    </Link>
                </template>
                <template #domain-cell="{ row }">
                    <span class="font-mono text-[13px] text-muted">{{ row.original.domain }}</span>
                </template>
                <template #contacts_count-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.contacts_count) }}</span>
                </template>
                <template #owner-cell="{ row }">
                    <span v-if="row.original.owner">{{ row.original.owner.name }}</span>
                    <span v-else class="text-dimmed">Unassigned</span>
                </template>
                <template #last_activity_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.last_activity_at) }}</span>
                </template>
            </UTable>
            <div class="flex items-center justify-between border-t border-default px-4 py-2.5 text-sm text-muted">
                <span>
                    {{ formatNumber((page - 1) * companies.per_page + 1) }} to
                    {{ formatNumber(Math.min(page * companies.per_page, companies.total)) }} of
                    {{ formatNumber(companies.total) }}
                </span>
                <UPagination
                    v-model:page="page"
                    :total="companies.total"
                    :items-per-page="companies.per_page"
                    size="sm"
                />
            </div>
        </div>
    </section>

    <UModal v-model:open="newOpen" title="New company">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Name" required>
                    <UInput v-model="newCompany.name" class="w-full" />
                </UFormField>
                <UFormField
                    label="Domain"
                    required
                    help="Must be unique. Existing contacts with this email domain are linked to the company."
                >
                    <UInput v-model="newCompany.domain" placeholder="example.com" class="w-full" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="newOpen = false" />
                <UButton
                    label="Create company"
                    :disabled="!newCompany.name || !newCompany.domain"
                    @click="newOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
