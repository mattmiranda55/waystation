<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime } from '@/lib/format';

interface Template {
    id: number;
    name: string;
    subject: string;
    has_text_part: boolean;
    campaigns_count: number;
    updated_at: string;
    updated_by: { id: number; name: string };
}

const props = defineProps<{
    filters: { search: string };
    templates: Template[];
}>();

const search = ref(props.filters.search);
const sorting = ref([{ id: 'updated_at', desc: true }]);

const rows = computed(() => {
    const term = search.value.trim().toLowerCase();
    if (!term) {
        return props.templates;
    }

    return props.templates.filter((template) => template.name.toLowerCase().includes(term));
});

const columns: TableColumn<Template>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'subject', header: 'Subject' },
    { id: 'parts', header: 'Parts' },
    { accessorKey: 'campaigns_count', header: 'Used by', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'updated_at', header: 'Updated' },
    { id: 'actions' },
];

function actions(template: Template): DropdownMenuItem[] {
    const inUse = template.campaigns_count > 0;

    return [
        { label: 'Edit', icon: 'i-lucide-pencil', to: `/templates/${template.id}/edit` },
        { label: 'Duplicate', icon: 'i-lucide-copy' },
        { label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', disabled: inUse },
    ];
}
</script>

<template>
    <Head title="Templates" />

    <PageHeader
        title="Templates"
        description="HTML email templates with a plain-text part and merge fields. Campaigns pick one when they are created."
    >
        <template #actions>
            <UButton label="New template" icon="i-lucide-plus" to="/templates/7/edit" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UInput v-model="search" icon="i-lucide-search" placeholder="Search templates" class="w-full sm:w-72" />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="rows"
                :columns="columns"
                :sorting-options="{ manualSorting: true }"
                empty="No templates match this search."
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #campaigns_count-header="{ column }">
                    <SortHeader :column="column" label="Used by" />
                </template>
                <template #updated_at-header="{ column }"><SortHeader :column="column" label="Updated" /></template>

                <template #name-cell="{ row }">
                    <Link
                        :href="`/templates/${row.original.id}/edit`"
                        class="font-medium text-highlighted hover:underline"
                    >
                        {{ row.original.name }}
                    </Link>
                </template>
                <template #subject-cell="{ row }">
                    <span class="font-mono text-[13px] text-muted">{{ row.original.subject }}</span>
                </template>
                <template #parts-cell="{ row }">
                    <div class="flex gap-1.5">
                        <StatusBadge tone="neutral" :dot="false">HTML</StatusBadge>
                        <StatusBadge v-if="row.original.has_text_part" tone="neutral" :dot="false">Text</StatusBadge>
                        <StatusBadge v-else tone="warn">No text part</StatusBadge>
                    </div>
                </template>
                <template #campaigns_count-cell="{ row }">
                    <span class="tabular-nums">
                        {{ row.original.campaigns_count }}
                        {{ row.original.campaigns_count === 1 ? 'campaign' : 'campaigns' }}
                    </span>
                </template>
                <template #updated_at-cell="{ row }">
                    <div class="tabular-nums">{{ formatDateTime(row.original.updated_at) }}</div>
                    <div class="text-xs text-muted">{{ row.original.updated_by.name }}</div>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu :items="actions(row.original)" :content="{ align: 'end' }">
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                aria-label="Template actions"
                            />
                        </UDropdownMenu>
                    </div>
                </template>
            </UTable>
        </div>
        <p class="text-xs text-muted">
            Templates used by a campaign can't be deleted. Duplicate one to change it safely.
        </p>
    </section>
</template>
