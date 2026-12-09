<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatNumber, plural } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';

interface AudienceList {
    id: number;
    name: string;
    kind: 'static' | 'segment';
    description: string | null;
    member_count: number;
    change_30d: number;
    trend: number[];
    owner: { id: number; name: string };
    updated_at: string;
}

const canManage = useCanManageMarketing();
const props = defineProps<{ lists: AudienceList[] }>();

const tab = ref('all');
const search = ref('');
const sorting = ref([{ id: 'member_count', desc: true }]);

const tabs = computed(() => [
    { label: 'All', value: 'all', badge: props.lists.length },
    {
        label: 'Static lists',
        value: 'static',
        badge: props.lists.filter((list) => list.kind === 'static').length,
    },
    {
        label: 'Segments',
        value: 'segment',
        badge: props.lists.filter((list) => list.kind === 'segment').length,
    },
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

function trendSummary(trend: number[]) {
    const first = trend[0];
    const last = trend[trend.length - 1];
    if (last > first) {
        return 'Growing over 12 weeks';
    }
    if (last < first) {
        return 'Shrinking over 12 weeks';
    }
    return 'Flat over 12 weeks';
}

const newListOpen = ref(false);
const newList = useForm({ name: '' });

function createList() {
    newList.post('/lists', { onSuccess: () => newList.reset() });
}
</script>

<template>
    <Head title="Lists and segments" />

    <PageHeader
        title="Lists and segments"
        :description="`${plural(tabs[1].badge, 'list')}, ${plural(tabs[2].badge, 'segment')}`"
    >
        <template #actions>
            <template v-if="canManage">
                <UButton
                    label="New list"
                    icon="i-lucide-list-plus"
                    color="neutral"
                    variant="outline"
                    @click="newListOpen = true"
                />
                <UButton label="New segment" icon="i-lucide-filter" to="/segments/create" />
            </template>
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="tab" :items="tabs" :content="false" variant="pill" size="sm" />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search by name…"
                aria-label="Search lists and segments"
                class="w-full sm:w-64"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable v-model:sorting="sorting" :data="rows" :columns="columns">
                <template #name-header="{ column }"><SortHeader :column="column" label="Name" /></template>
                <template #member_count-header="{ column }"><SortHeader :column="column" label="Members" /></template>
                <template #change_30d-header="{ column }"><SortHeader :column="column" label="30 days" /></template>
                <template #updated_at-header="{ column }"><SortHeader :column="column" label="Updated" /></template>

                <template #name-cell="{ row }">
                    <Link
                        v-if="row.original.kind === 'static' || canManage"
                        :href="href(row.original)"
                        class="font-medium text-highlighted hover:underline"
                    >
                        {{ row.original.name }}
                    </Link>
                    <span v-else class="font-medium text-highlighted">{{ row.original.name }}</span>
                    <p v-if="row.original.description" class="max-w-md truncate text-xs text-muted">
                        {{ row.original.description }}
                    </p>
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
                            'text-muted': row.original.change_30d === 0,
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
                    <span class="sr-only">{{ trendSummary(row.original.trend) }}</span>
                </template>
                <template #owner-cell="{ row }">
                    <span class="flex items-center gap-2">
                        <UAvatar :alt="row.original.owner.name" size="2xs" />
                        {{ row.original.owner.name }}
                    </span>
                </template>
                <template #updated_at-cell="{ row }">
                    <time :datetime="row.original.updated_at" class="text-muted">
                        {{ formatDate(row.original.updated_at) }}
                    </time>
                </template>
                <template #empty>
                    <div v-if="search" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">Nothing matches "{{ search }}".</p>
                        <UButton
                            label="Clear search"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="search = ''"
                        />
                    </div>
                    <div v-else-if="tab === 'segment'" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No segments yet.</p>
                        <UButton
                            v-if="canManage"
                            label="New segment"
                            icon="i-lucide-filter"
                            size="sm"
                            to="/segments/create"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No static lists yet.</p>
                        <UButton
                            v-if="canManage"
                            label="New list"
                            icon="i-lucide-list-plus"
                            size="sm"
                            @click="newListOpen = true"
                        />
                    </div>
                </template>
            </UTable>
        </div>
    </section>

    <UModal v-model:open="newListOpen" title="New static list" :ui="{ footer: 'justify-end' }">
        <template #body>
            <form id="new-list" @submit.prevent="createList">
                <UFormField label="Name" name="name" :error="newList.errors.name" required>
                    <UInput
                        v-model="newList.name"
                        name="name"
                        placeholder="Trade show: Web Summit"
                        autocomplete="off"
                        class="w-full"
                        autofocus
                    />
                </UFormField>
            </form>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="newListOpen = false" />
            <UButton type="submit" form="new-list" label="Create list" :loading="newList.processing" />
        </template>
    </UModal>
</template>
