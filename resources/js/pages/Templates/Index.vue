<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { useTimeoutFn } from '@vueuse/core';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, plural } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';

interface Template {
    id: number;
    name: string;
    subject: string;
    has_text_part: boolean;
    broadcasts_count: number;
    updated_at: string;
    updated_by: { id: number; name: string } | null;
}

const canManage = useCanManageMarketing();
const props = defineProps<{
    filters: { search: string };
    templates: Template[];
}>();

const confirm = useConfirm();

const search = ref(props.filters.search);
const sorting = ref([{ id: 'updated_at', desc: true }]);

const { start: searchSoon } = useTimeoutFn(
    () => {
        router.get('/templates', search.value ? { search: search.value } : {}, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    },
    300,
    { immediate: false },
);
watch(search, () => searchSoon());

const rows = computed(() => {
    const term = search.value.trim().toLowerCase();
    if (!term) {
        return props.templates;
    }

    return props.templates.filter(
        (template) => template.name.toLowerCase().includes(term) || template.subject.toLowerCase().includes(term),
    );
});

const columns: TableColumn<Template>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'subject', header: 'Subject' },
    { id: 'parts', header: 'Plain text' },
    { accessorKey: 'broadcasts_count', header: 'Used by', meta: { class: { th: 'text-right', td: 'text-right' } } },
    { accessorKey: 'updated_at', header: 'Updated' },
    { id: 'actions' },
];

async function destroy(template: Template) {
    const ok = await confirm({
        title: `Delete ${template.name}?`,
        description: "The template is removed for everyone. This can't be undone.",
        confirmLabel: 'Delete template',
        color: 'error',
    });
    if (ok) {
        router.delete(`/templates/${template.id}`, { preserveScroll: true });
    }
}

function actions(template: Template): DropdownMenuItem[] {
    const inUse = template.broadcasts_count > 0;

    return [
        { label: 'Edit', icon: 'i-lucide-pencil', to: `/templates/${template.id}/edit` },
        {
            label: 'Duplicate',
            icon: 'i-lucide-copy',
            onSelect: () => router.post(`/templates/${template.id}/duplicate`),
        },
        {
            label: 'Delete',
            icon: 'i-lucide-trash-2',
            color: 'error',
            disabled: inUse,
            description: inUse
                ? `Used by ${plural(template.broadcasts_count, 'broadcast')}. Duplicate it to make changes.`
                : undefined,
            onSelect: () => destroy(template),
        },
    ];
}
</script>

<template>
    <Head title="Templates" />

    <PageHeader title="Templates">
        <template #actions>
            <UButton v-if="canManage" label="New template" icon="i-lucide-plus" to="/templates/create" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UInput
            v-model="search"
            icon="i-lucide-search"
            placeholder="Search name or subject…"
            aria-label="Search templates"
            class="w-full sm:w-72"
        />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable v-model:sorting="sorting" :data="rows" :columns="columns">
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #broadcasts_count-header="{ column }">
                    <SortHeader :column="column" label="Used by" />
                </template>
                <template #updated_at-header="{ column }"><SortHeader :column="column" label="Updated" /></template>

                <template #name-cell="{ row }">
                    <Link
                        v-if="canManage"
                        :href="`/templates/${row.original.id}/edit`"
                        class="font-medium text-highlighted hover:underline"
                    >
                        {{ row.original.name }}
                    </Link>
                    <span v-else class="font-medium text-highlighted">{{ row.original.name }}</span>
                </template>
                <template #subject-cell="{ row }">
                    <span class="text-muted">{{ row.original.subject }}</span>
                </template>
                <template #parts-cell="{ row }">
                    <StatusBadge v-if="!row.original.has_text_part" tone="warn">Missing</StatusBadge>
                </template>
                <template #broadcasts_count-cell="{ row }">
                    <span class="tabular-nums">{{ plural(row.original.broadcasts_count, 'broadcast') }}</span>
                </template>
                <template #updated_at-cell="{ row }">
                    <div class="tabular-nums">{{ formatDateTime(row.original.updated_at) }}</div>
                    <div v-if="row.original.updated_by" class="text-xs text-muted">
                        {{ row.original.updated_by.name }}
                    </div>
                </template>
                <template #actions-cell="{ row }">
                    <div v-if="canManage" class="flex justify-end">
                        <UDropdownMenu
                            :items="actions(row.original)"
                            :content="{ align: 'end' }"
                            :ui="{ content: 'w-64' }"
                        >
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Actions for ${row.original.name}`"
                            />
                        </UDropdownMenu>
                    </div>
                </template>

                <template #empty>
                    <div v-if="search" class="flex flex-col items-center gap-3 py-6">
                        <p class="text-sm text-muted">No templates match this search.</p>
                        <UButton
                            label="Clear search"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="search = ''"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3 py-6">
                        <p class="text-sm text-muted">No templates yet. Broadcasts need one before they can send.</p>
                        <UButton
                            v-if="canManage"
                            label="New template"
                            icon="i-lucide-plus"
                            size="sm"
                            to="/templates/create"
                        />
                    </div>
                </template>
            </UTable>
        </div>
    </section>
</template>
