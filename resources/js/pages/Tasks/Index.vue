<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, taskTypes } from '@/lib/format';
import type { Paginated, TaskType } from '@/types';

interface Task {
    id: number;
    type: TaskType;
    title: string;
    note: string | null;
    contact: { id: number; name: string };
    company: { id: number; name: string } | null;
    sequence: { id: number; name: string; step: number } | null;
    owner: { id: number; name: string };
    due_at: string;
    completed_at: string | null;
}

type View = 'today' | 'upcoming' | 'overdue' | 'completed';

const props = defineProps<{
    filters: { view: View; type: 'all' | TaskType; team: boolean };
    counts: Record<View, number>;
    canViewTeam: boolean;
    tasks: Paginated & { data: Task[] };
}>();

const view = ref(props.filters.view);
const type = ref(props.filters.type);
const team = ref(props.filters.team);
const page = ref(props.tasks.page);
const perPage = ref(props.tasks.per_page);
const completed = ref<number[]>(props.tasks.data.filter((task) => task.completed_at).map((task) => task.id));

const viewLabels: Record<View, string> = {
    today: 'Due today',
    upcoming: 'Upcoming',
    overdue: 'Overdue',
    completed: 'Completed',
};

const tabs = computed(() =>
    (Object.keys(viewLabels) as View[]).map((value) => ({
        value,
        label: viewLabels[value],
        badge: {
            label: String(props.counts[value]),
            color: value === 'overdue' ? ('error' as const) : ('neutral' as const),
            variant: 'subtle' as const,
        },
    })),
);

const typeItems = [
    { value: 'all', label: 'All types' },
    ...(Object.keys(taskTypes) as TaskType[]).map((value) => ({ value, label: taskTypes[value].label })),
];

const rows = computed(() => props.tasks.data.filter((task) => type.value === 'all' || task.type === type.value));

const columns = computed<TableColumn<Task>[]>(() => [
    { id: 'done', header: '' },
    { accessorKey: 'title', header: 'Task' },
    { id: 'contact', header: 'Contact' },
    { id: 'sequence', header: 'From' },
    ...(team.value ? [{ id: 'owner', header: 'Owner' }] : []),
    { accessorKey: 'due_at', header: 'Due' },
]);

function toggle(task: Task, value: boolean | 'indeterminate') {
    if (value === true) {
        completed.value.push(task.id);
    } else {
        completed.value = completed.value.filter((id) => id !== task.id);
    }
}

watch([view, type, team, page, perPage], () => {
    const query = { view: view.value, type: type.value, team: team.value, page: page.value, per_page: perPage.value };

    router.get('/tasks', query, { preserveState: true, replace: true });
});
</script>

<template>
    <Head title="Tasks" />

    <PageHeader title="Tasks">
        <template #actions>
            <UButton label="New task" icon="i-lucide-plus" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="view" :items="tabs" :content="false" variant="link" size="sm" />
            <div class="flex flex-wrap items-center gap-4">
                <USwitch
                    v-if="canViewTeam"
                    v-model="team"
                    label="Show team tasks"
                    :ui="{ label: 'text-sm font-normal text-muted' }"
                />
                <USelect v-model="type" :items="typeItems" value-key="value" class="w-36" />
            </div>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="rows"
                :columns="columns"
                empty="No tasks here."
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #done-cell="{ row }">
                    <UCheckbox
                        :model-value="completed.includes(row.original.id)"
                        :aria-label="`Complete ${row.original.title}`"
                        @update:model-value="toggle(row.original, $event)"
                    />
                </template>
                <template #title-cell="{ row }">
                    <div class="flex items-start gap-2.5">
                        <UTooltip :text="taskTypes[row.original.type].label">
                            <UIcon
                                :name="taskTypes[row.original.type].icon"
                                class="mt-0.5 size-4 shrink-0 text-muted"
                            />
                        </UTooltip>
                        <div class="max-w-md min-w-0">
                            <div
                                class="truncate font-medium"
                                :class="
                                    completed.includes(row.original.id) ? 'text-muted line-through' : 'text-highlighted'
                                "
                            >
                                {{ row.original.title }}
                            </div>
                            <div v-if="row.original.note" class="truncate text-xs text-muted">
                                {{ row.original.note }}
                            </div>
                        </div>
                    </div>
                </template>
                <template #contact-cell="{ row }">
                    <Link :href="`/contacts/${row.original.contact.id}`" class="text-highlighted hover:underline">
                        {{ row.original.contact.name }}
                    </Link>
                    <div v-if="row.original.company" class="text-xs">
                        <Link :href="`/companies/${row.original.company.id}`" class="text-muted hover:underline">
                            {{ row.original.company.name }}
                        </Link>
                    </div>
                </template>
                <template #sequence-cell="{ row }">
                    <template v-if="row.original.sequence">
                        <Link :href="`/sequences/${row.original.sequence.id}`" class="hover:underline">
                            {{ row.original.sequence.name }}
                        </Link>
                        <div class="text-xs text-muted">Step {{ row.original.sequence.step }}</div>
                    </template>
                    <span v-else class="text-dimmed">Added by hand</span>
                </template>
                <template #owner-cell="{ row }">{{ row.original.owner.name }}</template>
                <template #due_at-cell="{ row }">
                    <span class="tabular-nums" :class="view === 'overdue' ? 'text-error' : 'text-muted'">
                        {{ formatDateTime(row.original.due_at) }}
                    </span>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="tasks.total" />
        </div>
    </section>
</template>
