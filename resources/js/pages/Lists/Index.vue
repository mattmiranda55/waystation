<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatNumber } from '@/lib/format';

interface AudienceList {
    id: number;
    name: string;
    kind: 'static' | 'segment';
    description: string;
    member_count: number;
    change_30d: number;
    trend: number[];
    owner: { id: number; name: string };
    updated_at: string;
}

const props = defineProps<{ lists: AudienceList[] }>();

const tab = ref('all');
const search = ref('');
const sorting = ref([{ id: 'member_count', desc: true }]);

const tabs = computed(() => [
    { label: 'All', value: 'all', badge: props.lists.length },
    { label: 'Static lists', value: 'static', badge: props.lists.filter((list) => list.kind === 'static').length },
    { label: 'Segments', value: 'segment', badge: props.lists.filter((list) => list.kind === 'segment').length },
]);

const rows = computed(() =>
    props.lists.filter(
        (list) =>
            (tab.value === 'all' || list.kind === tab.value) &&
            list.name.toLowerCase().includes(search.value.toLowerCase()),
    ),
);

const columns: TableColumn<AudienceList>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'kind', header: 'Kind' },
    { accessorKey: 'member_count', header: 'Members' },
    { accessorKey: 'change_30d', header: '30 days' },
    { id: 'growth', header: 'Growth, 12 weeks' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'updated_at', header: 'Updated' },
];

function href(list: AudienceList) {
    return list.kind === 'static' ? `/lists/${list.id}` : `/segments/${list.id}/edit`;
}

function signed(value: number) {
    if (value > 0) {
        return `+${formatNumber(value)}`;
    }

    return formatNumber(value);
}

const newListOpen = ref(false);
const newListName = ref('');
</script>

<template>
    <Head title="Lists and segments" />

    <PageHeader
        title="Lists and segments"
        description="Static lists hold the contacts you add. Segments update on their own from filters."
    >
        <template #actions>
            <UButton
                label="New list"
                icon="i-lucide-list-plus"
                color="neutral"
                variant="outline"
                @click="newListOpen = true"
            />
            <UButton label="New segment" icon="i-lucide-filter" to="/segments/5/edit" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="tab" :items="tabs" :content="false" variant="pill" size="sm" />
            <UInput v-model="search" icon="i-lucide-search" placeholder="Search by name" class="w-full sm:w-64" />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                v-model:sorting="sorting"
                :data="rows"
                :columns="columns"
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #member_count-header="{ column }"><SortHeader :column="column" label="Members" /></template>
                <template #change_30d-header="{ column }"><SortHeader :column="column" label="30 days" /></template>
                <template #updated_at-header="{ column }"><SortHeader :column="column" label="Updated" /></template>

                <template #name-cell="{ row }">
                    <Link :href="href(row.original)" class="font-medium text-highlighted hover:underline">
                        {{ row.original.name }}
                    </Link>
                    <p class="max-w-md truncate text-xs text-muted">{{ row.original.description }}</p>
                </template>
                <template #kind-cell="{ row }">
                    <StatusBadge :tone="row.original.kind === 'static' ? 'neutral' : 'accent'">
                        {{ row.original.kind === 'static' ? 'Static' : 'Segment' }}
                    </StatusBadge>
                </template>
                <template #member_count-cell="{ row }">
                    <span class="text-highlighted tabular-nums">{{ formatNumber(row.original.member_count) }}</span>
                </template>
                <template #change_30d-cell="{ row }">
                    <span
                        class="tabular-nums"
                        :class="{
                            'text-success': row.original.change_30d > 0,
                            'text-error': row.original.change_30d < 0,
                            'text-dimmed': row.original.change_30d === 0,
                        }"
                    >
                        {{ signed(row.original.change_30d) }}
                    </span>
                </template>
                <template #growth-cell="{ row }">
                    <div class="flex h-6 w-28 items-end gap-0.5" aria-hidden="true">
                        <span
                            v-for="(point, index) in row.original.trend"
                            :key="index"
                            class="flex-1 rounded-[1px] bg-primary"
                            :class="index === row.original.trend.length - 1 ? 'opacity-100' : 'opacity-30'"
                            :style="{ height: `${Math.max(point, 4)}%` }"
                        />
                    </div>
                </template>
                <template #owner-cell="{ row }">
                    <span class="flex items-center gap-2">
                        <UAvatar :alt="row.original.owner.name" size="2xs" />
                        {{ row.original.owner.name }}
                    </span>
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="text-muted">{{ formatDate(row.original.updated_at) }}</span>
                </template>
                <template #empty>
                    <div class="py-10 text-center text-sm text-muted">
                        No lists match that name. Clear the search to see all.
                    </div>
                </template>
            </UTable>
        </div>
        <p class="text-xs text-muted">
            Segments are recomputed every hour and again right before a campaign sends to them. Growth uses stored
            membership history.
        </p>
    </section>

    <UModal v-model:open="newListOpen" title="New static list">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Name" required>
                    <UInput v-model="newListName" placeholder="Trade show: Web Summit" class="w-full" autofocus />
                </UFormField>
                <p class="text-xs text-muted">
                    Add contacts from the list page, from a CSV import, or from a selection on the contacts page.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="newListOpen = false" />
                <UButton label="Create list" :disabled="!newListName.trim()" @click="newListOpen = false" />
            </div>
        </template>
    </UModal>
</template>
