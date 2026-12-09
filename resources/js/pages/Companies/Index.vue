<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';

import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated } from '@/types';

interface Company {
    id: number;
    name: string;
    domain: string | null;
    contacts_count: number;
    owner: { id: number; name: string } | null;
    last_activity_at: string | null;
}

const props = defineProps<{
    filters: { search: string; sort: string };
    companies: Paginated & { data: Company[] };
    exportColumns: ExportColumn[];
}>();

const search = ref(props.filters.search);

const { page, perPage, sorting } = useServerTable({
    url: () => '/companies',
    page: props.companies.page,
    perPage: props.companies.per_page,
    sort: props.filters.sort,
    search,
    filters: {},
});

const columns: TableColumn<Company>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'domain', header: 'Domain' },
    { accessorKey: 'contacts_count', header: 'Contacts' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];

const exportOpen = ref(false);

const newOpen = ref(false);
const newCompany = useForm({ name: '', domain: '' });

function validateCompany(): FormError[] {
    const errors: FormError[] = [];
    if (!newCompany.name.trim()) {
        errors.push({ name: 'name', message: 'Enter a company name.' });
    }
    if (!/^[a-z0-9-]+(\.[a-z0-9-]+)+$/i.test(newCompany.domain.trim())) {
        errors.push({ name: 'domain', message: 'Enter a domain like example.com.' });
    }
    return errors;
}

function createCompany() {
    newCompany.post('/companies');
}
</script>

<template>
    <Head title="Companies" />

    <PageHeader title="Companies" :description="plural(companies.total, 'company', 'companies')">
        <template #actions>
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
            <UButton label="New company" icon="i-lucide-plus" @click="newOpen = true" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UInput
            v-model="search"
            icon="i-lucide-search"
            placeholder="Search name or domain…"
            aria-label="Search companies"
            class="w-full sm:w-72"
        />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="companies.data"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                :ui="{ td: 'py-2.5' }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #contacts_count-header="{ column }">
                    <SortHeader :column="column" label="Contacts" />
                </template>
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
                    <span v-if="row.original.domain" class="font-mono text-xs text-muted" translate="no">
                        {{ row.original.domain }}
                    </span>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #contacts_count-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.contacts_count) }}</span>
                </template>
                <template #owner-cell="{ row }">
                    <span v-if="row.original.owner" class="flex items-center gap-2">
                        <UAvatar :alt="row.original.owner.name" size="2xs" />
                        {{ row.original.owner.name }}
                    </span>
                    <span v-else class="text-muted">Unassigned</span>
                </template>
                <template #last_activity_at-cell="{ row }">
                    <span v-if="!row.original.last_activity_at" class="text-muted">None</span>
                    <time v-else :datetime="row.original.last_activity_at" class="text-muted tabular-nums">
                        {{ formatDateTime(row.original.last_activity_at) }}
                    </time>
                </template>

                <template #empty>
                    <div v-if="search" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No companies match "{{ search }}".</p>
                        <UButton
                            label="Clear search"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="search = ''"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">
                            No companies yet. Contacts join a company automatically when their email domain matches.
                        </p>
                        <UButton label="New company" icon="i-lucide-plus" size="sm" @click="newOpen = true" />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="companies.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        url="/companies/export"
        singular="company"
        plural="companies"
        :count="companies.total"
        :filtered="search !== ''"
        :columns="exportColumns"
    />

    <UModal v-model:open="newOpen" title="New company" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="new-company"
                :state="newCompany"
                :validate="validateCompany"
                class="flex flex-col gap-4"
                @submit="createCompany"
            >
                <UFormField label="Name" name="name" required :error="newCompany.errors.name">
                    <UInput v-model="newCompany.name" name="name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Domain" name="domain" required :error="newCompany.errors.domain">
                    <UInput
                        v-model="newCompany.domain"
                        name="domain"
                        placeholder="example.com"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="newOpen = false" />
            <UButton type="submit" form="new-company" label="Create company" :loading="newCompany.processing" />
        </template>
    </UModal>
</template>
