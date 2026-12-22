<script setup lang="ts">
import type { DropdownMenuItem, FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { useTimeoutFn } from '@vueuse/core';
import { getLocalTimeZone, parseAbsoluteToLocal, Time, toCalendarDate, toTime, today } from '@internationalized/date';
import { computed, onMounted, ref, shallowRef, useTemplateRef, watch } from 'vue';

import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, plural, taskTypes } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated, TaskType } from '@/types';

interface Task {
    id: number;
    type: TaskType;
    title: string;
    note: string | null;
    contact: { id: number; name: string; email: string; phone: string | null } | null;
    company: { id: number; name: string } | null;
    sequence: { id: number; name: string; step: number; steps: number } | null;
    owner: { id: number; name: string } | null;
    due_at: string | null;
    completed_at: string | null;
}

interface ContactOption {
    id: number;
    name: string;
    company: string | null;
    owner: string;
}

type View = 'overdue' | 'today' | 'upcoming' | 'completed';

const props = defineProps<{
    filters: { view: View; type: 'all' | TaskType; team: boolean; sort: string };
    counts: Record<View, number>;
    canViewTeam: boolean;
    tasks: Paginated & { data: Task[] };
    contactOptions: ContactOption[];
    newFor: number | null;
    exportColumns: ExportColumn[];
}>();

const confirm = useConfirm();
const toast = useToast();

const view = ref(props.filters.view);
const type = ref(props.filters.type);
const team = ref(props.filters.team);

const { page, perPage } = useServerTable({
    url: () => '/tasks',
    page: props.tasks.page,
    perPage: props.tasks.per_page,
    sort: props.filters.sort,
    filters: { view, type, team },
});

const exportOpen = ref(false);
const completed = ref<number[]>([]);
watch(
    () => props.tasks.data,
    (tasks) => {
        completed.value = tasks.filter((task) => task.completed_at).map((task) => task.id);
    },
    { immediate: true },
);
const rows = computed(() => props.tasks.data);

const viewLabels: Record<View, string> = {
    overdue: 'Overdue',
    today: 'Due today',
    upcoming: 'Upcoming',
    completed: 'Completed',
};

const tabs = computed(() =>
    (Object.keys(viewLabels) as View[]).map((value) => ({
        value,
        label: viewLabels[value],
        badge: {
            label: String(props.counts[value]),
            color: value === 'overdue' && props.counts.overdue > 0 ? ('error' as const) : ('neutral' as const),
            variant: 'subtle' as const,
        },
    })),
);

const typeOptions = (Object.keys(taskTypes) as TaskType[]).map((value) => ({ value, label: taskTypes[value].label }));
const typeItems = [{ value: 'all', label: 'All types' }, ...typeOptions];

const columns = computed<TableColumn<Task>[]>(() => [
    { id: 'done', header: '' },
    { accessorKey: 'title', header: 'Task' },
    { id: 'contact', header: 'Contact' },
    { id: 'sequence', header: 'From' },
    ...(team.value ? [{ id: 'owner', header: 'Owner' }] : []),
    { accessorKey: 'due_at', header: view.value === 'completed' ? 'Completed' : 'Due' },
    { id: 'actions', header: '' },
]);

const visitOptions = { preserveScroll: true, preserveState: true };

function toggle(task: Task, value: boolean | 'indeterminate') {
    if (value !== true) {
        completed.value = completed.value.filter((id) => id !== task.id);
        router.delete(`/tasks/${task.id}/completion`, visitOptions);
        return;
    }

    completed.value.push(task.id);
    router.post(
        `/tasks/${task.id}/completion`,
        {},
        {
            ...visitOptions,
            onSuccess: () =>
                toast.add({
                    title: 'Task completed',
                    description: task.title,
                    color: 'success',
                    actions: [
                        {
                            label: 'Undo',
                            color: 'neutral',
                            variant: 'outline',
                            onClick: () => router.delete(`/tasks/${task.id}/completion`, visitOptions),
                        },
                    ],
                }),
        },
    );
}

async function remove(task: Task) {
    const confirmed = await confirm({
        title: 'Delete this task?',
        description: task.contact
            ? `"${task.title}" for ${task.contact.name} is deleted. This can't be undone.`
            : `"${task.title}" is deleted. This can't be undone.`,
        confirmLabel: 'Delete task',
    });
    if (confirmed) {
        router.delete(`/tasks/${task.id}`, visitOptions);
    }
}

function rowActions(task: Task): DropdownMenuItem[][] {
    return [
        [
            { label: 'Edit task', icon: 'i-lucide-pencil', onSelect: () => openTask('edit', task) },
            { label: 'Reschedule', icon: 'i-lucide-calendar-clock', onSelect: () => openTask('reschedule', task) },
        ],
        [{ label: 'Delete task', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => remove(task) }],
    ];
}

const emptyText: Record<View, string> = {
    overdue: 'Nothing is overdue.',
    today: 'Nothing is due today.',
    upcoming: 'Nothing is scheduled after today.',
    completed: 'No completed tasks yet. Tasks you check off show up here.',
};

type TaskMode = 'new' | 'edit' | 'reschedule';

const modeText: Record<TaskMode, { title: string; submit: string }> = {
    new: { title: 'New task', submit: 'Add task' },
    edit: { title: 'Edit task', submit: 'Save task' },
    reschedule: { title: 'Reschedule task', submit: 'Reschedule' },
};

const formRef = useTemplateRef('formRef');
const taskOpen = ref(false);
const taskMode = ref<TaskMode>('new');
const editingId = ref<number | null>(null);
const saving = ref(false);
const taskForm = ref({ type: 'call' as TaskType, contact_id: undefined as number | undefined, title: '', note: '' });
const dueDate = shallowRef(today(getLocalTimeZone()));
const dueTime = shallowRef(new Time(9, 0));

const contactSearch = ref('');
const { start: searchSoon } = useTimeoutFn(
    () => router.reload({ only: ['contactOptions'], data: { contact_search: contactSearch.value }, preserveUrl: true }),
    250,
    { immediate: false },
);
watch(contactSearch, () => searchSoon());

// The chosen contact stays listed when a new search replaces the options.
const picked = ref<ContactOption | null>(null);
watch(
    () => taskForm.value.contact_id,
    (id) => {
        const option = props.contactOptions.find((contact) => contact.id === id);
        if (option) {
            picked.value = option;
        }
    },
);

const contactItems = computed(() => {
    const options =
        picked.value && !props.contactOptions.some((option) => option.id === picked.value?.id)
            ? [picked.value, ...props.contactOptions]
            : props.contactOptions;
    return options.map((contact) => ({
        value: contact.id,
        label: contact.name,
        description: contact.company ? contact.company : undefined,
    }));
});

const assignedTo = computed(() => {
    if (taskMode.value !== 'new') {
        return undefined;
    }
    const contact = picked.value && picked.value.id === taskForm.value.contact_id ? picked.value : null;
    return contact ? `Assigned to ${contact.owner}` : undefined;
});

function openTask(mode: TaskMode, task: Task | null = null, contactId: number | undefined = undefined) {
    taskMode.value = mode;
    editingId.value = task ? task.id : null;
    formRef.value?.clear();
    if (task) {
        taskForm.value = {
            type: task.type,
            contact_id: task.contact ? task.contact.id : undefined,
            title: task.title,
            note: task.note ? task.note : '',
        };
        picked.value = task.contact
            ? {
                  id: task.contact.id,
                  name: task.contact.name,
                  company: task.company ? task.company.name : null,
                  owner: '',
              }
            : null;
        if (task.due_at) {
            const due = parseAbsoluteToLocal(task.due_at);
            dueDate.value = toCalendarDate(due);
            dueTime.value = toTime(due);
        }
    } else {
        taskForm.value = { type: 'call', contact_id: contactId, title: '', note: '' };
        picked.value = props.contactOptions.find((contact) => contact.id === contactId) || null;
        dueDate.value = today(getLocalTimeZone());
        dueTime.value = new Time(9, 0);
    }
    taskOpen.value = true;
}

onMounted(() => {
    if (props.newFor) {
        openTask('new', null, props.newFor);
    }
});

// Tasks made through the API can have no contact, and stay that way when edited.
const contactOptional = computed(() => rows.value.find((task) => task.id === editingId.value)?.contact === null);

function validateTask(state: typeof taskForm.value) {
    const errors: FormError[] = [];
    if (state.contact_id === undefined && !contactOptional.value) {
        errors.push({ name: 'contact_id', message: 'Choose a contact.' });
    }
    if (state.title.trim() === '') {
        errors.push({ name: 'title', message: 'Add a title.' });
    }
    return errors;
}

function saveTask() {
    const pad = (value: number) => String(value).padStart(2, '0');
    const payload = {
        ...taskForm.value,
        due_date: dueDate.value.toString(),
        due_time: `${pad(dueTime.value.hour)}:${pad(dueTime.value.minute)}`,
    };
    const options = {
        ...visitOptions,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => (taskOpen.value = false),
        onError: (errors: Record<string, string>) =>
            formRef.value?.setErrors(Object.entries(errors).map(([name, message]) => ({ name, message }))),
    };
    if (editingId.value === null) {
        router.post('/tasks', payload, options);
    } else {
        router.patch(`/tasks/${editingId.value}`, payload, options);
    }
}
</script>

<template>
    <Head title="Tasks" />

    <PageHeader title="Tasks" :description="`${plural(counts.today, 'task')} due today`">
        <template #actions>
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
            <UButton label="New task" icon="i-lucide-plus" @click="openTask('new')" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs
                v-model="view"
                :items="tabs"
                :content="false"
                variant="link"
                size="sm"
                class="max-w-full items-start overflow-x-auto [scrollbar-width:none]"
                :ui="{ list: 'w-max min-w-full' }"
            />
            <div class="flex flex-wrap items-center gap-4">
                <USwitch
                    v-if="canViewTeam"
                    v-model="team"
                    label="Show team tasks"
                    :ui="{ label: 'text-sm font-normal text-muted' }"
                />
                <USelect v-model="type" :items="typeItems" value-key="value" aria-label="Filter by type" class="w-36" />
            </div>
        </div>

        <UAlert
            v-if="view === 'today' && counts.overdue > 0"
            color="error"
            variant="subtle"
            icon="i-lucide-alarm-clock"
            :title="`${plural(counts.overdue, 'task')} overdue from earlier days`"
            :actions="[
                { label: 'Show overdue', color: 'error', variant: 'outline', onClick: () => (view = 'overdue') },
            ]"
        />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="rows" :columns="columns">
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
                                aria-hidden="true"
                            />
                        </UTooltip>
                        <span class="sr-only">{{ taskTypes[row.original.type].label }}:</span>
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
                    <span v-if="!row.original.contact" class="text-muted">No contact</span>
                    <Link
                        v-else
                        :href="`/contacts/${row.original.contact.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.contact.name }}
                    </Link>
                    <div v-if="row.original.contact" class="text-xs text-muted">
                        <a
                            v-if="row.original.type === 'call' && row.original.contact.phone"
                            :href="`tel:${row.original.contact.phone}`"
                            class="tabular-nums hover:underline"
                        >
                            {{ row.original.contact.phone }}
                        </a>
                        <a
                            v-else-if="row.original.type === 'email'"
                            :href="`mailto:${row.original.contact.email}`"
                            class="hover:underline"
                        >
                            {{ row.original.contact.email }}
                        </a>
                        <Link
                            v-else-if="row.original.company"
                            :href="`/companies/${row.original.company.id}`"
                            class="hover:underline"
                        >
                            {{ row.original.company.name }}
                        </Link>
                    </div>
                </template>
                <template #sequence-cell="{ row }">
                    <template v-if="row.original.sequence">
                        <Link :href="`/sequences/${row.original.sequence.id}`" class="hover:underline">
                            {{ row.original.sequence.name }}
                        </Link>
                        <div class="text-xs text-muted tabular-nums">
                            Step {{ row.original.sequence.step }} of {{ row.original.sequence.steps }}
                        </div>
                    </template>
                    <span v-else class="text-muted">Added by hand</span>
                </template>
                <template #owner-cell="{ row }">{{ row.original.owner ? row.original.owner.name : '' }}</template>
                <template #due_at-cell="{ row }">
                    <time
                        v-if="view === 'completed' && row.original.completed_at"
                        :datetime="row.original.completed_at"
                        class="text-muted tabular-nums"
                    >
                        {{ formatDateTime(row.original.completed_at) }}
                    </time>
                    <span v-else-if="!row.original.due_at" class="text-muted">No due date</span>
                    <time
                        v-else
                        :datetime="row.original.due_at"
                        class="tabular-nums"
                        :class="view === 'overdue' ? 'text-error' : 'text-muted'"
                    >
                        {{ formatDateTime(row.original.due_at) }}
                    </time>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu :items="rowActions(row.original)" :content="{ align: 'end' }">
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                :aria-label="`Actions for ${row.original.title}`"
                            />
                        </UDropdownMenu>
                    </div>
                </template>

                <template #empty>
                    <div v-if="type !== 'all'" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">
                            No {{ taskTypes[type].label.toLowerCase() }} tasks in {{ viewLabels[view].toLowerCase() }}.
                        </p>
                        <UButton
                            label="Show all types"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="type = 'all'"
                        />
                    </div>
                    <div v-else-if="view === 'completed'" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">{{ emptyText.completed }}</p>
                        <UButton
                            label="Show tasks due today"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="view = 'today'"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">{{ emptyText[view] }}</p>
                        <UButton label="New task" icon="i-lucide-plus" size="sm" @click="openTask('new')" />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="tasks.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        url="/tasks/export"
        singular="task"
        :count="tasks.total"
        filtered
        :columns="exportColumns"
    />

    <UModal v-model:open="taskOpen" :title="modeText[taskMode].title" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="task-form"
                ref="formRef"
                :state="taskForm"
                :validate="validateTask"
                :validate-on="[]"
                class="flex flex-col gap-4"
                @submit="saveTask"
            >
                <template v-if="taskMode !== 'reschedule'">
                    <URadioGroup v-model="taskForm.type" legend="Type" :items="typeOptions" orientation="horizontal" />
                    <UFormField label="Contact" name="contact_id" :help="assignedTo" :required="!contactOptional">
                        <USelectMenu
                            v-model="taskForm.contact_id"
                            v-model:search-term="contactSearch"
                            ignore-filter
                            :items="contactItems"
                            value-key="value"
                            placeholder="Choose a contact…"
                            :search-input="{ placeholder: 'Search contacts…' }"
                            class="w-full"
                        />
                    </UFormField>
                    <UFormField label="Title" name="title" required>
                        <UInput v-model="taskForm.title" placeholder="Call to book the demo…" class="w-full" />
                    </UFormField>
                </template>
                <p v-else class="text-sm text-muted">{{ taskForm.title }}</p>
                <div class="grid grid-cols-2 gap-4">
                    <UFormField label="Due date" name="due_date">
                        <UInputDate v-model="dueDate" class="w-full" />
                    </UFormField>
                    <UFormField label="Time" name="due_time">
                        <UInputTime v-model="dueTime" class="w-full" />
                    </UFormField>
                </div>
                <UFormField v-if="taskMode !== 'reschedule'" label="Note" name="note">
                    <UTextarea
                        v-model="taskForm.note"
                        :rows="3"
                        placeholder="Anything to know before you start…"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="taskOpen = false" />
            <UButton type="submit" form="task-form" :label="modeText[taskMode].submit" :loading="saving" />
        </template>
    </UModal>
</template>
