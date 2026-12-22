<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import CustomFieldInputs from '@/components/CustomFieldInputs.vue';
import type { DripStatus } from '@/components/DripStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import {
    dripEnrollmentStatuses,
    enrollmentStatuses,
    formatDate,
    formatDateTime,
    lifecycleStages,
    suppressionReasons,
    taskTypes,
} from '@/lib/format';
import type {
    CustomFieldInput,
    DripEnrollmentStatus,
    EnrollmentStatus,
    LifecycleStage,
    SuppressionReason,
    TaskType,
} from '@/types';

type ActivityType =
    | 'suppression'
    | 'click'
    | 'open'
    | 'sent'
    | 'received'
    | 'bounce'
    | 'sequence'
    | 'note'
    | 'lifecycle'
    | 'company'
    | 'created';

interface Enrollment {
    id: number;
    sequence: { id: number; name: string };
    status: EnrollmentStatus;
    step: number;
    steps: number;
    next: { label: string; at: string } | null;
    enrolled_at: string;
    ended_at: string | null;
    can_unenroll: boolean;
}

interface DripEnrollment {
    id: number;
    drip: { id: number; name: string };
    drip_status: DripStatus;
    status: DripEnrollmentStatus;
    sent: number;
    next: { label: string; at: string } | null;
    waiting_for: string | null;
    started_at: string;
    ended_at: string | null;
}

interface Task {
    id: number;
    type: TaskType;
    title: string;
    due_at: string | null;
    overdue: boolean;
    can_complete: boolean;
    sequence: { id: number; name: string } | null;
}

interface Activity {
    id: string;
    type: ActivityType;
    title: string;
    detail: string | null;
    link: { label: string; href: string } | null;
    at: string;
    actor: string | null;
    note_id: number | null;
}

const props = defineProps<{
    contact: {
        id: number;
        name: string;
        full_name: string | null;
        email: string;
        company: { id: number; name: string; domain: string | null } | null;
        job_title: string | null;
        reports_to: { id: number; name: string } | null;
        owner: { id: number; name: string } | null;
        lifecycle_stage: LifecycleStage;
        source: string | null;
        tags: string[];
        created_at: string;
        custom: Record<string, string | number>;
        hidden_at: string | null;
        engagement: {
            last_sent_at: string | null;
            last_opened_at: string | null;
            last_clicked_at: string | null;
        };
    };
    suppression: {
        id: number;
        reason: SuppressionReason;
        source: string;
        suppressed_at: string;
    } | null;
    can_edit: boolean;
    fields: CustomFieldInput[];
    tags?: string[];
    companies?: { id: number; name: string }[];
    owners: { id: number; name: string }[];
    colleagues: {
        id: number;
        name: string;
        job_title: string | null;
        reports_to_id: number | null;
    }[];
    subscriptions: {
        id: number;
        name: string;
        status: 'subscribed' | 'unsubscribed' | 'unspecified';
        at: string | null;
    }[];
    memberships: {
        type: 'static' | 'segment';
        id: number;
        name: string;
        joined_at: string;
    }[];
    lists: { id: number; name: string }[];
    enrollments: Enrollment[];
    drips: DripEnrollment[];
    can_market: boolean;
    sequences: { id: number; name: string }[];
    today: string;
    tasks: Task[];
    activity: Activity[];
}>();

const toast = useToast();
const confirm = useConfirm();

const stage = ref(props.contact.lifecycle_stage);
const owner = ref(props.contact.owner ? props.contact.owner.id : undefined);
const note = ref('');
const savingNote = ref(false);
const savingProperty = ref(false);

function save(changes: Record<string, string | number | null>, title: string) {
    const contactId = props.contact.id;
    router.patch(`/contacts/${props.contact.id}`, changes, {
        preserveScroll: true,
        preserveState: true,
        onStart: () => (savingProperty.value = true),
        onFinish: () => {
            stage.value = props.contact.lifecycle_stage;
            owner.value = props.contact.owner?.id;
            reportsTo.value = props.contact.reports_to?.id ?? null;
            jobTitle.value = props.contact.job_title ?? '';
            savingProperty.value = false;
        },
        onSuccess: () => toast.add({ title, icon: 'i-lucide-check', color: 'success' }),
        onError: (errors) =>
            toast.add({
                title: 'Contact change wasn’t saved',
                description: Object.values(errors)[0],
                color: 'error',
                actions: [
                    {
                        label: 'Retry',
                        onClick: () => {
                            if (props.contact.id === contactId && !savingProperty.value) {
                                save(changes, title);
                            }
                        },
                    },
                ],
            }),
    });
}

watch(stage, (value) => {
    if (value === props.contact.lifecycle_stage) {
        return;
    }
    save({ lifecycle_stage: value }, `Lifecycle stage set to ${lifecycleStages[value].label}`);
});

watch(owner, (value) => {
    if (value === props.contact.owner?.id) {
        return;
    }
    const next = props.owners.find((item) => item.id === value);
    save({ owner_id: value === undefined ? null : value }, `Owner set to ${next ? next.name : 'nobody'}`);
});

const jobTitle = ref(props.contact.job_title === null ? '' : props.contact.job_title);

function saveJobTitle() {
    const value = jobTitle.value.trim();
    jobTitle.value = value;
    if (value === (props.contact.job_title ?? '')) {
        return;
    }
    save({ job_title: value }, value ? 'Job title saved' : 'Job title removed');
}

const reportsTo = ref(props.contact.reports_to ? props.contact.reports_to.id : null);

function reportsBelow(id: number): number[] {
    return props.colleagues
        .filter((colleague) => colleague.reports_to_id === id)
        .flatMap((colleague) => [colleague.id, ...reportsBelow(colleague.id)]);
}

const reportsToOptions = computed(() => {
    const below = reportsBelow(props.contact.id);

    return props.colleagues.filter((colleague) => !below.includes(colleague.id));
});

watch(reportsTo, (value) => {
    if (value === (props.contact.reports_to?.id ?? null)) {
        return;
    }
    const next = props.colleagues.find((colleague) => colleague.id === value);
    save({ reports_to_id: value }, next ? `Reports to set to ${next.name}` : 'Reports to cleared');
});

const editingNote = ref<number | null>(null);
const noteDraft = ref('');
const updatingNote = ref(false);

function editNote(item: Activity) {
    editingNote.value = item.note_id;
    noteDraft.value = item.detail ?? '';
}

function updateNote() {
    router.patch(
        `/contacts/${props.contact.id}/notes/${editingNote.value}`,
        { body: noteDraft.value },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (updatingNote.value = true),
            onFinish: () => (updatingNote.value = false),
            onSuccess: () => {
                editingNote.value = null;
                toast.add({ title: 'Note saved', icon: 'i-lucide-check', color: 'success' });
            },
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

async function deleteNote(item: Activity) {
    const confirmed = await confirm({
        title: 'Delete this note?',
        description: "It's removed for everyone. This can't be undone.",
        confirmLabel: 'Delete note',
    });
    if (confirmed) {
        router.delete(`/contacts/${props.contact.id}/notes/${item.note_id}`, {
            preserveScroll: true,
            preserveState: true,
            onSuccess: () => toast.add({ title: 'Note deleted', color: 'success' }),
        });
    }
}

function saveNote() {
    router.post(
        `/contacts/${props.contact.id}/notes`,
        { body: note.value },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (savingNote.value = true),
            onFinish: () => (savingNote.value = false),
            onSuccess: () => {
                note.value = '';
                toast.add({
                    title: 'Note saved',
                    icon: 'i-lucide-check',
                    color: 'success',
                });
            },
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

const editOpen = ref(false);
const editing = ref(false);
const editErrors = ref<Record<string, string>>({});
const edit = ref(currentProperties());

function currentProperties() {
    return {
        email: props.contact.email,
        name: props.contact.full_name ?? '',
        company_id: props.contact.company?.id ?? null,
        source: props.contact.source ?? '',
        tags: [...props.contact.tags],
        custom_fields: Object.fromEntries(props.fields.map((field) => [field.key, field.value])),
    };
}

function openEdit() {
    edit.value = currentProperties();
    editErrors.value = {};
    editOpen.value = true;
    router.reload({ only: ['tags', 'companies'] });
}

const tagOptions = computed(() => [...new Set([...(props.tags ?? []), ...edit.value.tags])]);

function addTag(name: string) {
    const tag = name.trim();
    if (tag && !edit.value.tags.some((other) => other.toLowerCase() === tag.toLowerCase())) {
        edit.value.tags.push(tag);
    }
}

function validateEdit(state: typeof edit.value): FormError[] {
    return state.email.trim() ? [] : [{ name: 'email', message: 'Enter an email address.' }];
}

function saveProperties() {
    router.patch(`/contacts/${props.contact.id}`, edit.value, {
        preserveScroll: true,
        preserveState: true,
        onStart: () => (editing.value = true),
        onFinish: () => (editing.value = false),
        onError: (errors) => (editErrors.value = errors),
        onSuccess: () => {
            editOpen.value = false;
            reportsTo.value = props.contact.reports_to?.id ?? null;
            toast.add({ title: 'Contact saved', icon: 'i-lucide-check', color: 'success' });
        },
    });
}

function exportContact() {
    const columns = ['email', 'name', 'job_title', 'company', 'lifecycle_stage', 'owner', 'tags', 'source'];
    const params = new URLSearchParams({ 'ids[]': String(props.contact.id) });
    for (const column of [...columns, 'created_at', 'last_activity_at', ...props.fields.map((field) => field.key)]) {
        params.append('columns[]', column);
    }
    window.location.href = `/contacts/export?${params}`;
}

async function deleteContact() {
    const confirmed = await confirm({
        title: `Delete ${props.contact.name}?`,
        description:
            'The contact, its notes and its activity are removed. If the address is on the suppression list, it stays there.',
        confirmLabel: 'Delete contact',
    });
    if (!confirmed) {
        return;
    }
    router.delete(`/contacts/${props.contact.id}`);
}

const emptyActivity: Record<string, string> = {
    all: 'No activity yet.',
    email: 'No email activity yet.',
    notes: 'No notes yet. Add one above.',
    changes: 'No changes yet.',
};
const filter = ref('all');

const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

const filterTabs = [
    { label: 'All', value: 'all' },
    { label: 'Email', value: 'email' },
    { label: 'Notes', value: 'notes' },
    { label: 'Changes', value: 'changes' },
];

const groups: Record<string, ActivityType[]> = {
    email: ['sent', 'received', 'bounce', 'open', 'click', 'suppression'],
    notes: ['note'],
    changes: ['sequence', 'lifecycle', 'company', 'created'],
};

const icons: Record<ActivityType, { icon: string; class: string }> = {
    suppression: { icon: 'i-lucide-shield-ban', class: 'bg-error/10 text-error' },
    click: {
        icon: 'i-lucide-mouse-pointer-click',
        class: 'bg-primary/10 text-primary',
    },
    open: { icon: 'i-lucide-mail-open', class: 'bg-primary/10 text-primary' },
    sent: { icon: 'i-lucide-send', class: 'bg-elevated text-muted' },
    received: { icon: 'i-lucide-mail', class: 'bg-info/10 text-info' },
    bounce: { icon: 'i-lucide-mail-x', class: 'bg-error/10 text-error' },
    sequence: { icon: 'i-lucide-route', class: 'bg-elevated text-muted' },
    note: { icon: 'i-lucide-sticky-note', class: 'bg-warning/10 text-warning' },
    lifecycle: { icon: 'i-lucide-milestone', class: 'bg-info/10 text-info' },
    company: { icon: 'i-lucide-building-2', class: 'bg-elevated text-muted' },
    created: { icon: 'i-lucide-user-plus', class: 'bg-elevated text-muted' },
};

const visibleActivity = computed(() => {
    if (filter.value === 'all') {
        return props.activity;
    }

    return props.activity.filter((item) => groups[filter.value].includes(item.type));
});

const listOpen = ref(false);
const targetList = ref<number>();
const addingToList = ref(false);

function addToList() {
    router.post(
        `/lists/${targetList.value}/members`,
        { contacts: [props.contact.id] },
        {
            preserveScroll: true,
            onStart: () => (addingToList.value = true),
            onFinish: () => (addingToList.value = false),
            onSuccess: () => {
                listOpen.value = false;
                targetList.value = undefined;
            },
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

const actions = [
    [
        {
            label: 'Add to list',
            icon: 'i-lucide-list-plus',
            disabled: !props.lists.length,
            onSelect: () => (listOpen.value = true),
        },
        {
            label: 'Export contact',
            icon: 'i-lucide-download',
            onSelect: exportContact,
        },
    ],
    [
        {
            label: 'Delete contact',
            icon: 'i-lucide-trash-2',
            color: 'error' as const,
            disabled: !props.can_edit,
            onSelect: deleteContact,
        },
    ],
];

function engagementDate(value: string | null) {
    return value ? formatDateTime(value) : 'Never';
}

const activeEnrollment = computed(() =>
    props.enrollments.find((item) => item.status === 'active' || item.status === 'paused'),
);
const pastEnrollments = computed(() => props.enrollments.filter((item) => item !== activeEnrollment.value));

const enrollBlocked = computed(() => {
    if (props.suppression) {
        return "Suppressed addresses can't be enrolled.";
    }
    return props.contact.hidden_at ? "Contacts of rejected leads can't be enrolled." : undefined;
});

const enrollOpen = ref(false);
const enrolling = ref(false);
const enrollSequence = ref<number | undefined>(undefined);

function enroll() {
    router.post(
        `/sequences/${enrollSequence.value}/enrollments`,
        { source: 'contacts', contacts: [props.contact.id], start: props.today },
        {
            preserveScroll: true,
            onStart: () => (enrolling.value = true),
            onFinish: () => (enrolling.value = false),
            onSuccess: () => (enrollOpen.value = false),
            onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
        },
    );
}

async function unenroll(enrollment: Enrollment) {
    const confirmed = await confirm({
        title: `Unenroll from ${enrollment.sequence.name}?`,
        description: 'No more emails or tasks from this sequence. Open tasks it created stay on the task list.',
        confirmLabel: 'Unenroll',
    });
    if (confirmed) {
        router.delete(`/sequences/${enrollment.sequence.id}/enrollments/${enrollment.id}`, { preserveScroll: true });
    }
}

async function removeFromDrip(enrollment: DripEnrollment) {
    const confirmed = await confirm({
        title: `Remove from ${enrollment.drip.name}?`,
        description: 'No more emails from this drip campaign. Joining the list again won’t restart it.',
        confirmLabel: 'Remove',
    });
    if (confirmed) {
        router.delete(`/drip-campaigns/${enrollment.drip.id}/enrollments/${enrollment.id}`, { preserveScroll: true });
    }
}

function completeTask(task: Task) {
    const options = { preserveScroll: true, preserveState: true };
    router.post(
        `/tasks/${task.id}/completion`,
        {},
        {
            ...options,
            onSuccess: () =>
                toast.add({
                    title: 'Task completed',
                    icon: 'i-lucide-check',
                    color: 'success',
                    actions: [
                        {
                            label: 'Undo',
                            color: 'neutral',
                            variant: 'outline',
                            onClick: () => router.delete(`/tasks/${task.id}/completion`, options),
                        },
                    ],
                }),
        },
    );
}
</script>

<template>
    <Head :title="contact.name" />

    <PageHeader :title="contact.name" :back="{ href: '/contacts', label: 'Contacts' }">
        <template #badges>
            <StatusBadge :tone="lifecycleStages[stage].tone">{{ lifecycleStages[stage].label }}</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 flex flex-wrap items-center gap-x-2 text-sm text-muted">
                <span class="font-mono" translate="no">{{ contact.email }}</span>
                <template v-if="contact.company">
                    <span aria-hidden="true">at</span>
                    <Link :href="`/companies/${contact.company.id}`" class="text-highlighted hover:underline">
                        {{ contact.company.name }}
                    </Link>
                </template>
            </p>
        </template>
        <template #actions>
            <UDropdownMenu :items="actions" :content="{ align: 'end' }">
                <UButton icon="i-lucide-ellipsis" color="neutral" variant="outline" aria-label="More actions" />
            </UDropdownMenu>
        </template>
    </PageHeader>

    <UAlert
        v-if="contact.hidden_at"
        color="neutral"
        variant="soft"
        icon="i-lucide-eye-off"
        :title="`Hidden since ${formatDate(contact.hidden_at)} because the lead was rejected`"
        description="This contact is left out of contact lists, segments and sends. Move the lead back to New or Qualified to show it again."
        :actions="[
            {
                label: 'View lead',
                color: 'neutral',
                variant: 'outline',
                to: `/leads?status=rejected&search=${encodeURIComponent(contact.email)}`,
            },
        ]"
    />

    <UAlert
        v-if="suppression"
        color="error"
        variant="soft"
        icon="i-lucide-shield-ban"
        :title="`${suppressionReasons[suppression.reason].label} from ${suppression.source} on ${formatDate(suppression.suppressed_at)}`"
        description="No broadcast or sequence email is sent to this address until someone removes it from the suppression list."
        :actions="[
            {
                label: 'View suppression',
                color: 'error',
                variant: 'outline',
                to: `/suppressions/${suppression.id}`,
            },
        ]"
    />

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-[340px_1fr]">
        <aside class="flex flex-col gap-4">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Properties</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="stage-label" class="text-muted">Lifecycle stage</dt>
                        <dd>
                            <USelect
                                v-model="stage"
                                :disabled="savingProperty || !can_edit"
                                :items="stageOptions"
                                value-key="value"
                                size="sm"
                                variant="ghost"
                                aria-labelledby="stage-label"
                                class="w-36"
                            />
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="owner-label" class="text-muted">Owner</dt>
                        <dd>
                            <USelectMenu
                                v-model="owner"
                                :disabled="savingProperty || !can_edit"
                                :search-input="false"
                                :clear="can_edit"
                                placeholder="Nobody"
                                :items="owners"
                                value-key="id"
                                label-key="name"
                                size="sm"
                                variant="ghost"
                                aria-labelledby="owner-label"
                                class="w-36"
                            />
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Company</dt>
                        <dd>
                            <Link
                                v-if="contact.company"
                                :href="`/companies/${contact.company.id}`"
                                class="text-highlighted hover:underline"
                            >
                                {{ contact.company.name }}
                            </Link>
                            <span v-else class="text-muted">None</span>
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="job-title-label" class="shrink-0 text-muted">Job title</dt>
                        <dd class="min-w-0">
                            <UInput
                                v-model="jobTitle"
                                :disabled="savingProperty || !can_edit"
                                size="sm"
                                variant="ghost"
                                placeholder="Add job title"
                                aria-labelledby="job-title-label"
                                autocomplete="off"
                                class="w-44 max-w-full"
                                @change="saveJobTitle"
                                @keydown.enter="($event.target as HTMLInputElement).blur()"
                            />
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="reports-to-label" class="shrink-0 text-muted">Reports to</dt>
                        <dd class="min-w-0">
                            <USelectMenu
                                v-if="contact.company"
                                v-model="reportsTo"
                                :disabled="savingProperty || !can_edit"
                                :items="reportsToOptions"
                                value-key="id"
                                label-key="name"
                                description-key="job_title"
                                placeholder="Nobody"
                                clear
                                size="sm"
                                variant="ghost"
                                aria-labelledby="reports-to-label"
                                :content="{ align: 'end' }"
                                class="w-44 max-w-full"
                            />
                            <span v-else class="text-muted">Add a company first</span>
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Source</dt>
                        <dd v-if="contact.source">{{ contact.source }}</dd>
                        <dd v-else class="text-muted">None</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Created</dt>
                        <dd>{{ formatDate(contact.created_at) }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Tags</dt>
                        <dd class="flex flex-wrap justify-end gap-1">
                            <UBadge
                                v-for="tag in contact.tags"
                                :key="tag"
                                :label="tag"
                                color="neutral"
                                variant="outline"
                                size="sm"
                            />
                        </dd>
                    </div>
                    <div
                        v-for="(value, key) in contact.custom"
                        :key="key"
                        class="flex justify-between gap-4 px-4 py-2.5"
                    >
                        <dt class="text-muted">{{ key }}</dt>
                        <dd>{{ value }}</dd>
                    </div>
                </dl>
                <template v-if="can_edit" #footer>
                    <UButton
                        label="Edit properties"
                        icon="i-lucide-pencil"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="openEdit"
                    />
                </template>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold text-highlighted">Sequence</h2>
                        <UTooltip v-if="!activeEnrollment" :text="enrollBlocked" :disabled="!enrollBlocked">
                            <span>
                                <UButton
                                    label="Enroll"
                                    icon="i-lucide-plus"
                                    color="neutral"
                                    variant="outline"
                                    size="xs"
                                    :disabled="enrollBlocked !== undefined"
                                    @click="enrollOpen = true"
                                />
                            </span>
                        </UTooltip>
                    </div>
                </template>
                <div v-if="activeEnrollment" class="flex flex-col gap-2 px-4 py-3 text-sm">
                    <div class="flex items-start justify-between gap-3">
                        <Link
                            :href="`/sequences/${activeEnrollment.sequence.id}`"
                            class="font-medium text-highlighted hover:underline"
                        >
                            {{ activeEnrollment.sequence.name }}
                        </Link>
                        <StatusBadge :tone="enrollmentStatuses[activeEnrollment.status].tone">
                            {{ enrollmentStatuses[activeEnrollment.status].label }}
                        </StatusBadge>
                    </div>
                    <UProgress
                        :model-value="activeEnrollment.step"
                        :max="activeEnrollment.steps"
                        size="xs"
                        :aria-label="`Step ${activeEnrollment.step} of ${activeEnrollment.steps}`"
                    />
                    <div class="flex flex-wrap justify-between gap-x-3 text-xs text-muted">
                        <span>Step {{ activeEnrollment.step }} of {{ activeEnrollment.steps }}</span>
                        <span v-if="activeEnrollment.next">
                            Next: {{ activeEnrollment.next.label }},
                            {{ formatDateTime(activeEnrollment.next.at) }}
                        </span>
                    </div>
                    <div v-if="activeEnrollment.can_unenroll">
                        <UButton
                            label="Unenroll"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            class="-ml-2"
                            @click="unenroll(activeEnrollment)"
                        />
                    </div>
                </div>
                <p v-else-if="!pastEnrollments.length" class="px-4 py-3 text-sm text-muted">Never enrolled.</p>
                <ul
                    v-if="pastEnrollments.length"
                    class="divide-y divide-default border-default text-sm"
                    :class="activeEnrollment && 'border-t'"
                >
                    <li
                        v-for="enrollment in pastEnrollments"
                        :key="enrollment.id"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <div class="min-w-0">
                            <Link :href="`/sequences/${enrollment.sequence.id}`" class="block truncate hover:underline">
                                {{ enrollment.sequence.name }}
                            </Link>
                            <div v-if="enrollment.ended_at" class="text-xs text-muted">
                                Ended {{ formatDate(enrollment.ended_at) }}
                            </div>
                        </div>
                        <StatusBadge :tone="enrollmentStatuses[enrollment.status].tone">
                            {{ enrollmentStatuses[enrollment.status].label }}
                        </StatusBadge>
                    </li>
                </ul>
            </UCard>

            <UCard v-if="drips.length" :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Drip campaigns</h2>
                </template>
                <ul class="divide-y divide-default text-sm">
                    <li v-for="enrollment in drips" :key="enrollment.id" class="flex flex-col gap-1 px-4 py-2.5">
                        <div class="flex items-start justify-between gap-3">
                            <Link
                                :href="`/drip-campaigns/${enrollment.drip.id}`"
                                class="min-w-0 truncate font-medium text-highlighted hover:underline"
                            >
                                {{ enrollment.drip.name }}
                            </Link>
                            <StatusBadge
                                v-if="enrollment.status === 'active' && enrollment.drip_status === 'paused'"
                                tone="warn"
                            >
                                Paused
                            </StatusBadge>
                            <StatusBadge v-else :tone="dripEnrollmentStatuses[enrollment.status].tone">
                                {{ dripEnrollmentStatuses[enrollment.status].label }}
                            </StatusBadge>
                        </div>
                        <div class="text-xs text-muted">
                            {{ enrollment.sent === 1 ? '1 email sent' : `${enrollment.sent} emails sent` }}
                            <template v-if="enrollment.ended_at">
                                · Ended {{ formatDate(enrollment.ended_at) }}
                            </template>
                        </div>
                        <div v-if="enrollment.next" class="text-xs text-muted">
                            Next: {{ enrollment.next.label }}, {{ formatDateTime(enrollment.next.at) }}
                        </div>
                        <div v-else-if="enrollment.waiting_for" class="text-xs text-muted">
                            Waiting for {{ enrollment.waiting_for }}
                        </div>
                        <div v-if="enrollment.status === 'active' && can_market">
                            <UButton
                                label="Remove"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                class="-ml-2"
                                @click="removeFromDrip(enrollment)"
                            />
                        </div>
                    </li>
                </ul>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold text-highlighted">Tasks</h2>
                        <UButton
                            label="Add task"
                            icon="i-lucide-plus"
                            color="neutral"
                            variant="outline"
                            size="xs"
                            :to="`/tasks?new=1&contact=${contact.id}`"
                        />
                    </div>
                </template>
                <p v-if="!tasks.length" class="px-4 py-3 text-sm text-muted">No open tasks.</p>
                <ul v-else class="divide-y divide-default text-sm">
                    <li v-for="task in tasks" :key="task.id" class="flex items-start gap-3 px-4 py-2.5">
                        <UCheckbox
                            :model-value="false"
                            :aria-label="`Mark ${task.title} done`"
                            :disabled="!task.can_complete"
                            class="mt-0.5"
                            @update:model-value="completeTask(task)"
                        />
                        <div class="min-w-0 flex-1">
                            <div class="flex items-center gap-1.5">
                                <UIcon :name="taskTypes[task.type].icon" class="size-3.5 shrink-0 text-muted" />
                                <span class="truncate text-highlighted">{{ task.title }}</span>
                            </div>
                            <div class="mt-0.5 text-xs" :class="task.overdue ? 'text-error' : 'text-muted'">
                                <template v-if="task.due_at">
                                    {{ task.overdue ? 'Overdue, due' : 'Due' }}
                                    {{ formatDateTime(task.due_at) }}
                                </template>
                                <template v-else>No due date</template>
                                <template v-if="task.sequence">
                                    <span class="text-muted">, from {{ task.sequence.name }}</span>
                                </template>
                            </div>
                        </div>
                    </li>
                </ul>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Email engagement</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last sent</dt>
                        <dd class="tabular-nums">
                            {{ engagementDate(contact.engagement.last_sent_at) }}
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last opened</dt>
                        <dd class="tabular-nums">
                            {{ engagementDate(contact.engagement.last_opened_at) }}
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last clicked</dt>
                        <dd class="tabular-nums">
                            {{ engagementDate(contact.engagement.last_clicked_at) }}
                        </dd>
                    </div>
                </dl>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Subscriptions</h2></template>
                <p v-if="!subscriptions.length" class="px-4 py-3 text-sm text-muted">No subscription types yet.</p>
                <ul v-else class="divide-y divide-default text-sm">
                    <li
                        v-for="subscription in subscriptions"
                        :key="subscription.id"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <div>
                            <div>{{ subscription.name }}</div>
                            <div v-if="subscription.at" class="text-xs text-muted">
                                Since {{ formatDate(subscription.at) }}
                            </div>
                        </div>
                        <StatusBadge :tone="subscription.status === 'subscribed' ? 'ok' : 'neutral'">
                            <template v-if="subscription.status === 'unspecified'">Not specified</template>
                            <template v-else-if="subscription.status === 'subscribed'">Subscribed</template>
                            <template v-else>Opted out</template>
                        </StatusBadge>
                    </li>
                </ul>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Lists and segments</h2></template>
                <p v-if="!memberships.length" class="px-4 py-3 text-sm text-muted">Not in any list or segment.</p>
                <ul v-else class="divide-y divide-default text-sm">
                    <li
                        v-for="membership in memberships"
                        :key="`${membership.type}-${membership.id}`"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <span class="flex min-w-0 items-center gap-2">
                            <UIcon
                                :name="membership.type === 'static' ? 'i-lucide-list' : 'i-lucide-list-filter'"
                                class="size-4 shrink-0 text-muted"
                            />
                            <Link
                                v-if="membership.type === 'static' || can_market"
                                :href="
                                    membership.type === 'static'
                                        ? `/lists/${membership.id}`
                                        : `/segments/${membership.id}/edit`
                                "
                                class="truncate hover:underline"
                            >
                                {{ membership.name }}
                            </Link>
                            <span v-else class="truncate">{{ membership.name }}</span>
                        </span>
                        <span class="text-xs text-muted">Joined {{ formatDate(membership.joined_at) }}</span>
                    </li>
                </ul>
            </UCard>
        </aside>

        <section class="flex min-w-0 flex-col gap-4">
            <UCard>
                <div class="flex flex-col gap-3">
                    <UTextarea
                        v-model="note"
                        :rows="3"
                        placeholder="Add a note about this contact…"
                        aria-label="Note"
                        class="w-full"
                        autoresize
                    />
                    <div class="flex justify-end">
                        <UButton label="Save note" :disabled="!note.trim()" :loading="savingNote" @click="saveNote" />
                    </div>
                </div>
            </UCard>

            <div class="flex items-center justify-between">
                <h2 class="text-sm font-semibold text-highlighted">Activity</h2>
                <UTabs v-model="filter" :items="filterTabs" :content="false" size="xs" variant="pill" />
            </div>

            <p
                v-if="!visibleActivity.length"
                class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
            >
                {{ emptyActivity[filter] }}
            </p>
            <ol v-else class="relative flex flex-col">
                <li v-for="(item, index) in visibleActivity" :key="item.id" class="relative flex gap-3 pb-5">
                    <span
                        v-if="index < visibleActivity.length - 1"
                        class="absolute top-8 bottom-0 left-4 w-px bg-(--ui-border-accented)"
                        aria-hidden="true"
                    />
                    <span
                        class="relative grid size-8 shrink-0 place-items-center rounded-full"
                        :class="icons[item.type].class"
                    >
                        <UIcon :name="icons[item.type].icon" class="size-4" />
                    </span>
                    <div class="min-w-0 flex-1 pt-1">
                        <div class="flex flex-wrap items-baseline justify-between gap-x-4">
                            <p class="text-sm font-medium text-highlighted">
                                {{ item.title }}
                            </p>
                            <time :datetime="item.at" class="text-xs text-muted tabular-nums">
                                {{ formatDateTime(item.at) }}
                            </time>
                        </div>
                        <div v-if="item.note_id && item.note_id === editingNote" class="mt-1 flex flex-col gap-2">
                            <UTextarea v-model="noteDraft" :rows="3" aria-label="Edit note" class="w-full" autoresize />
                            <div class="flex justify-end gap-2">
                                <UButton
                                    label="Cancel"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    @click="editingNote = null"
                                />
                                <UButton
                                    label="Save note"
                                    size="xs"
                                    :disabled="!noteDraft.trim()"
                                    :loading="updatingNote"
                                    @click="updateNote"
                                />
                            </div>
                        </div>
                        <p
                            v-else-if="item.detail"
                            class="mt-1 text-sm break-words text-muted"
                            :class="
                                item.type === 'note' &&
                                'rounded-md border border-default bg-default p-3 whitespace-pre-line text-default'
                            "
                        >
                            {{ item.detail }}
                        </p>
                        <div class="mt-1 flex flex-wrap gap-x-3 text-xs text-muted">
                            <span v-if="item.actor">By {{ item.actor }}</span>
                            <Link v-if="item.link" :href="item.link.href" class="text-primary hover:underline">
                                {{ item.link.label }}
                            </Link>
                            <template v-if="item.note_id && item.note_id !== editingNote">
                                <button
                                    type="button"
                                    class="hover:text-highlighted hover:underline"
                                    @click="editNote(item)"
                                >
                                    Edit
                                </button>
                                <button
                                    type="button"
                                    class="hover:text-error hover:underline"
                                    @click="deleteNote(item)"
                                >
                                    Delete
                                </button>
                            </template>
                        </div>
                    </div>
                </li>
            </ol>
        </section>
    </div>

    <UModal v-model:open="editOpen" title="Edit properties" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="edit-contact"
                :state="edit"
                :validate="validateEdit"
                class="flex flex-col gap-4"
                @submit="saveProperties"
            >
                <UFormField label="Email" name="email" required :error="editErrors.email">
                    <UInput v-model="edit.email" type="email" autocomplete="off" spellcheck="false" class="w-full" />
                </UFormField>
                <UFormField label="Name" name="name" :error="editErrors.name">
                    <UInput v-model="edit.name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField
                    label="Company"
                    name="company_id"
                    :error="editErrors.company_id"
                    help="Moving to another company clears who this contact reports to."
                >
                    <USelectMenu
                        v-model="edit.company_id"
                        :items="companies ?? (contact.company ? [contact.company] : [])"
                        :loading="!companies"
                        value-key="id"
                        label-key="name"
                        placeholder="None"
                        clear
                        virtualize
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Tags" name="tags" :error="editErrors.tags">
                    <USelectMenu
                        v-model="edit.tags"
                        :items="tagOptions"
                        multiple
                        create-item
                        placeholder="None"
                        class="w-full"
                        @create="addTag"
                    />
                </UFormField>
                <UFormField label="Source" name="source" :error="editErrors.source">
                    <UInput v-model="edit.source" autocomplete="off" class="w-full" />
                </UFormField>
                <CustomFieldInputs v-model="edit.custom_fields" :fields="fields" :errors="editErrors" />
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="editOpen = false" />
            <UButton type="submit" form="edit-contact" label="Save contact" :loading="editing" />
        </template>
    </UModal>

    <UModal v-model:open="listOpen" title="Add to list" :ui="{ footer: 'justify-end' }">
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
            <UButton label="Add to list" :disabled="!targetList" :loading="addingToList" @click="addToList" />
        </template>
    </UModal>

    <UModal v-model:open="enrollOpen" :title="`Enroll ${contact.name}`" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UFormField label="Sequence" name="sequence">
                <USelectMenu
                    v-model="enrollSequence"
                    :items="sequences"
                    value-key="id"
                    label-key="name"
                    placeholder="Choose a sequence…"
                    class="w-full"
                />
            </UFormField>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="enrollOpen = false" />
            <UButton label="Enroll" :disabled="enrollSequence === undefined" :loading="enrolling" @click="enroll" />
        </template>
    </UModal>
</template>
