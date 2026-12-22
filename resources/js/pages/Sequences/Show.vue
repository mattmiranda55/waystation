<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { useTimeoutFn } from '@vueuse/core';
import { today } from '@internationalized/date';
import { computed, ref, shallowRef, watch } from 'vue';

import EnrollmentPlan, { type Plan } from '@/components/EnrollmentPlan.vue';
import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import {
    enrollmentStatuses,
    formatDate,
    formatDateTime,
    formatNumber,
    formatPercent,
    plural,
    ratio,
    sequenceStatuses,
} from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { EnrollmentStatus, Paginated, SequenceStatus } from '@/types';

interface StepSummary {
    number: number;
    type: 'email' | 'task';
    label: string;
    business_day: number;
    sent: number;
    opened: number | null;
    clicked: number | null;
    replied: number | null;
    completed: number | null;
    fillable: boolean;
    templates: { name: string; sent: number; opened: number; clicked: number; replied: number }[] | null;
}

interface Enrollment {
    id: number;
    contact: { id: number; name: string; email: string };
    company: { id: number; name: string } | null;
    owner: { id: number; name: string; active: boolean };
    current_step: number;
    status: EnrollmentStatus;
    note: string | null;
    next_step_at: string | null;
    can_unenroll: boolean;
}

type SkipReason = 'no_mailbox' | 'in_sequence' | 'suppressed' | 'not_owner';

interface ContactOption {
    id: number;
    name: string;
    email: string;
    owner: string;
    skip: SkipReason | null;
    skip_detail: string | null;
}

type StatusFilter = 'all' | EnrollmentStatus;

const props = defineProps<{
    sequence: {
        id: number;
        name: string;
        status: SequenceStatus;
        owner: { id: number; name: string };
        steps_count: number;
        created_at: string;
        can_edit: boolean;
    };
    stats: { enrolled: number; active: number; replied: number; bounced: number; finished: number };
    steps: StepSummary[];
    pausedForDeparture: { user: { id: number; name: string }; count: number } | null;
    filters: { status: StatusFilter; search: string; sort: string };
    enrollments: Paginated & { data: Enrollment[] };
    segments: { id: number; name: string; contacts: number; skipped: number }[];
    contactOptions: ContactOption[];
    reps: { id: number; name: string }[];
    exportColumns: ExportColumn[];
    timezone: string;
    plan?: Plan | null;
}>();

const confirm = useConfirm();

const status = ref(props.filters.status);
const search = ref(props.filters.search);

const { page, perPage } = useServerTable({
    url: () => `/sequences/${props.sequence.id}`,
    page: props.enrollments.page,
    perPage: props.enrollments.per_page,
    sort: props.filters.sort,
    filters: { status },
    search,
});

const filtered = computed(() => status.value !== 'all' || search.value !== '');
const exportOpen = ref(false);

const statusItems = [
    { value: 'all', label: 'All statuses' },
    ...(Object.keys(enrollmentStatuses) as EnrollmentStatus[]).map((value) => ({
        value,
        label: enrollmentStatuses[value].label,
    })),
];

const columns: TableColumn<Enrollment>[] = [
    { id: 'contact', header: 'Contact' },
    { id: 'company', header: 'Company' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'current_step', header: 'Step' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'next_step_at', header: 'Next step' },
    { id: 'actions', header: '' },
];

const right = { class: { th: 'text-right', td: 'text-right' } };

const stepColumns: TableColumn<StepSummary>[] = [
    { id: 'step', header: 'Step', meta: { class: { td: 'whitespace-normal' } } },
    { accessorKey: 'business_day', header: 'When' },
    { accessorKey: 'sent', header: 'Sent or created', meta: right },
    { id: 'opened', header: 'Opened or completed', meta: right },
    { accessorKey: 'clicked', header: 'Clicked', meta: right },
    { accessorKey: 'replied', header: 'Replied', meta: right },
];

function rate(part: number, whole: number) {
    const value = ratio(part, whole);
    return value === null ? undefined : formatPercent(value);
}

const finishedHint = computed(() => {
    const value = rate(props.stats.finished, props.stats.enrolled);
    return value === undefined ? undefined : `${value} with no reply`;
});

const sequenceStatus = computed(() => props.sequence.status);

async function togglePause() {
    if (sequenceStatus.value === 'paused') {
        router.delete(`/sequences/${props.sequence.id}/pause`, { preserveScroll: true });
        return;
    }

    const confirmed = await confirm({
        title: 'Pause this sequence?',
        description: `${plural(props.stats.active, 'active enrollment')} stop at their current step. Resume to pick up from the same step.`,
        confirmLabel: 'Pause sequence',
        color: 'warning',
    });
    if (confirmed) {
        router.post(`/sequences/${props.sequence.id}/pause`, {}, { preserveScroll: true });
    }
}

async function unenroll(enrollment: Enrollment) {
    const confirmed = await confirm({
        title: `Unenroll ${enrollment.contact.name}?`,
        description: 'No more steps go out to this contact from this sequence. Tasks that are already open stay open.',
        confirmLabel: 'Unenroll',
    });
    if (confirmed) {
        router.delete(`/sequences/${props.sequence.id}/enrollments/${enrollment.id}`, { preserveScroll: true });
    }
}

const skipLabels: Record<SkipReason, string> = {
    no_mailbox: "Owner hasn't connected a mailbox",
    in_sequence: 'Already in an active sequence',
    suppressed: 'On the suppression list',
    not_owner: "You can't edit this contact",
};

const enrollOpen = ref(false);
const enrolling = ref(false);
const enrollForm = ref({
    source: 'contacts' as 'contacts' | 'segment',
    contacts: [] as number[],
    segment: props.segments.length > 0 ? props.segments[0].id : undefined,
});
const enrollStart = shallowRef(today(props.timezone));
const enrollErrors = ref<Record<string, string>>({});

const contactSearch = ref('');
const { start: searchSoon } = useTimeoutFn(
    () => router.reload({ only: ['contactOptions'], data: { contact_search: contactSearch.value }, preserveUrl: true }),
    250,
    { immediate: false },
);
watch(contactSearch, () => searchSoon());

// Picked contacts stay listed when a new search replaces the options.
const picked = ref(new Map<number, ContactOption>());
watch(
    () => enrollForm.value.contacts,
    (ids) => {
        const next = new Map<number, ContactOption>();
        for (const id of ids) {
            const option = props.contactOptions.find((contact) => contact.id === id) || picked.value.get(id);
            if (option) {
                next.set(id, option);
            }
        }
        picked.value = next;
    },
);

const sourceItems = [
    { value: 'contacts', label: 'Pick contacts' },
    { value: 'segment', label: 'From a segment' },
];

const contactItems = computed(() =>
    [
        ...[...picked.value.values()].filter(
            (contact) => !props.contactOptions.some((option) => option.id === contact.id),
        ),
        ...props.contactOptions,
    ].map((contact) => ({
        value: contact.id,
        label: contact.name,
        description: contact.skip
            ? contact.skip_detail
                ? `${skipLabels[contact.skip]}: ${contact.skip_detail}`
                : skipLabels[contact.skip]
            : `${contact.email}, owned by ${contact.owner}`,
        disabled: contact.skip !== null,
    })),
);
const skippedContacts = computed(() => props.contactOptions.filter((contact) => contact.skip !== null).length);

const segmentItems = computed(() =>
    props.segments.map((segment) => ({
        value: segment.id,
        label: segment.name,
        description: plural(segment.contacts, 'contact'),
    })),
);
const selectedSegment = computed(() => props.segments.find((segment) => segment.id === enrollForm.value.segment));

const enrollCount = computed(() => {
    if (enrollForm.value.source === 'contacts') {
        return enrollForm.value.contacts.length;
    }
    return selectedSegment.value ? selectedSegment.value.contacts - selectedSegment.value.skipped : 0;
});

function enroll() {
    router.post(
        `/sequences/${props.sequence.id}/enrollments`,
        {
            source: enrollForm.value.source,
            contacts: enrollForm.value.contacts,
            segment_id: enrollForm.value.segment,
            start: enrollStart.value.toString(),
        },
        {
            preserveScroll: true,
            onStart: () => (enrolling.value = true),
            onFinish: () => (enrolling.value = false),
            onError: (errors) => (enrollErrors.value = errors),
            onSuccess: () => {
                enrollErrors.value = {};
                enrollOpen.value = false;
                enrollForm.value.contacts = [];
            },
        },
    );
}

const viewer = usePage().props.auth.user;
const canReassign = viewer !== null && ['admin', 'manager'].includes(viewer.role);

const reassignOpen = ref(false);
const reassignTarget = ref<Enrollment | null>(null);
const reassignTo = ref<number>();
const repItems = computed(() => props.reps.map((rep) => ({ value: rep.id, label: rep.name })));

function openReassign(enrollment: Enrollment | null) {
    reassignTarget.value = enrollment;
    reassignTo.value = undefined;
    reassignOpen.value = true;
}

function reassign() {
    router.post(
        `/sequences/${props.sequence.id}/reassignment`,
        {
            enrollment_id: reassignTarget.value?.id,
            from_user_id: reassignTarget.value ? undefined : props.pausedForDeparture?.user.id,
            to_user_id: reassignTo.value,
        },
        { preserveScroll: true, onSuccess: () => (reassignOpen.value = false) },
    );
}

const planOpen = ref(false);
const planFor = ref<number>();
const loadedPlan = shallowRef<Plan | null>(null);

watch(
    () => props.plan,
    (plan) => {
        if (plan) {
            loadedPlan.value = plan;
        }
    },
    { immediate: true },
);

const shownPlan = computed(() => {
    const plan = props.plan || loadedPlan.value;

    return plan && plan.enrollment_id === planFor.value ? plan : null;
});

function openPlan(enrollment: Enrollment) {
    planFor.value = enrollment.id;
    planOpen.value = true;
    router.reload({ only: ['plan'], data: { plan: enrollment.id }, preserveUrl: true });
}

function clearFilters() {
    status.value = 'all';
    search.value = '';
}
</script>

<template>
    <Head :title="sequence.name" />

    <PageHeader :title="sequence.name" :back="{ href: '/sequences', label: 'Sequences' }">
        <template #badges>
            <StatusBadge :tone="sequenceStatuses[sequenceStatus].tone">
                {{ sequenceStatuses[sequenceStatus].label }}
            </StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                {{ plural(sequence.steps_count, 'step') }}. Created by {{ sequence.owner.name }} on
                {{ formatDate(sequence.created_at) }}.
            </p>
        </template>
        <template #actions>
            <UButton
                v-if="sequence.can_edit"
                label="Edit steps"
                icon="i-lucide-pencil"
                color="neutral"
                variant="outline"
                :to="`/sequences/${sequence.id}/edit`"
            />
            <UButton
                label="Duplicate"
                icon="i-lucide-copy"
                color="neutral"
                variant="outline"
                @click="router.post(`/sequences/${sequence.id}/duplicate`)"
            />
            <UButton
                v-if="sequence.can_edit"
                :label="sequenceStatus === 'paused' ? 'Resume sequence' : 'Pause sequence'"
                :icon="sequenceStatus === 'paused' ? 'i-lucide-play' : 'i-lucide-pause'"
                color="neutral"
                variant="outline"
                @click="togglePause"
            />
            <UTooltip text="Resume the sequence to enroll contacts." :disabled="sequenceStatus === 'active'">
                <span>
                    <UButton
                        label="Enroll contacts"
                        icon="i-lucide-user-plus"
                        :disabled="sequenceStatus !== 'active'"
                        @click="enrollOpen = true"
                    />
                </span>
            </UTooltip>
        </template>
    </PageHeader>

    <UAlert
        v-if="pausedForDeparture"
        color="warning"
        variant="subtle"
        icon="i-lucide-user-x"
        :title="`${plural(pausedForDeparture.count, 'enrollment')} paused because ${pausedForDeparture.user.name} left`"
        description="Their contacts need a new owner. Once reassigned, emails send from the new owner's mailbox."
        :actions="
            canReassign
                ? [
                      {
                          label: 'Reassign contacts',
                          color: 'warning',
                          variant: 'solid',
                          onClick: () => openReassign(null),
                      },
                  ]
                : []
        "
    />

    <section class="grid grid-cols-2 gap-3 md:grid-cols-5">
        <StatCard label="Enrolled" :value="formatNumber(stats.enrolled)" />
        <StatCard label="Active" :value="formatNumber(stats.active)" />
        <StatCard
            label="Replied"
            :value="formatNumber(stats.replied)"
            :hint="rate(stats.replied, stats.enrolled)"
            swatch="bg-success"
        />
        <StatCard
            label="Bounced"
            :value="formatNumber(stats.bounced)"
            :hint="rate(stats.bounced, stats.enrolled)"
            swatch="bg-error"
        />
        <StatCard label="Finished" :value="formatNumber(stats.finished)" :hint="finishedHint" />
    </section>

    <section class="flex flex-col gap-3">
        <h2 class="text-lg font-semibold text-highlighted">Steps</h2>
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="steps" :columns="stepColumns">
                <template #step-cell="{ row }">
                    <div class="flex items-center gap-2">
                        <span class="w-5 text-muted tabular-nums">{{ row.original.number }}</span>
                        <UIcon
                            :name="row.original.type === 'email' ? 'i-lucide-mail' : 'i-lucide-list-checks'"
                            class="size-4 shrink-0 text-muted"
                        />
                        <span class="sr-only">{{ row.original.type === 'email' ? 'Email:' : 'Task:' }}</span>
                        <span class="text-highlighted">{{ row.original.label }}</span>
                        <UBadge
                            v-if="row.original.fillable"
                            label="Fillable"
                            color="neutral"
                            variant="subtle"
                            size="sm"
                        />
                    </div>
                    <ul
                        v-if="row.original.templates && row.original.templates.length > 0"
                        class="mt-1 ml-13 flex flex-col"
                    >
                        <li v-for="template in row.original.templates" :key="template.name" class="text-xs text-muted">
                            {{ template.name }}: {{ formatNumber(template.sent) }} sent,
                            <template v-if="row.original.opened !== null">
                                {{ formatNumber(template.opened) }} opened
                                <span class="tabular-nums">{{ rate(template.opened, template.sent) }}</span>,
                            </template>
                            <template v-if="row.original.clicked !== null">
                                {{ formatNumber(template.clicked) }} clicked
                                <span class="tabular-nums">{{ rate(template.clicked, template.sent) }}</span>,
                            </template>
                            {{ formatNumber(template.replied) }} replied
                            <span class="tabular-nums">{{ rate(template.replied, template.sent) }}</span>
                        </li>
                    </ul>
                </template>
                <template #business_day-cell="{ row }">
                    <span class="text-muted">Business day {{ row.original.business_day }}</span>
                </template>
                <template #sent-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.sent) }}</span>
                </template>
                <template #opened-cell="{ row }">
                    <template v-if="row.original.type === 'email' && row.original.opened !== null">
                        <span class="tabular-nums">{{ formatNumber(row.original.opened) }}</span>
                        <span class="ml-1 text-xs text-muted tabular-nums">{{
                            rate(row.original.opened, row.original.sent)
                        }}</span>
                    </template>
                    <template v-else-if="row.original.completed !== null">
                        <span class="tabular-nums">{{ formatNumber(row.original.completed) }}</span>
                        <span class="ml-1 text-xs text-muted">completed</span>
                    </template>
                </template>
                <template #clicked-cell="{ row }">
                    <template v-if="row.original.clicked !== null">
                        <span class="tabular-nums">{{ formatNumber(row.original.clicked) }}</span>
                        <span class="ml-1 text-xs text-muted tabular-nums">{{
                            rate(row.original.clicked, row.original.sent)
                        }}</span>
                    </template>
                    <span v-else class="sr-only">Not tracked</span>
                </template>
                <template #replied-cell="{ row }">
                    <template v-if="row.original.replied !== null">
                        <span class="tabular-nums">{{ formatNumber(row.original.replied) }}</span>
                        <span class="ml-1 text-xs text-muted tabular-nums">{{
                            rate(row.original.replied, row.original.sent)
                        }}</span>
                    </template>
                    <span v-else class="sr-only">Not tracked for tasks</span>
                </template>
            </UTable>
        </div>
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-lg font-semibold text-highlighted">Enrollments</h2>
            <div class="flex flex-wrap items-center gap-2">
                <USelect
                    v-model="status"
                    :items="statusItems"
                    value-key="value"
                    aria-label="Filter by status"
                    class="w-40"
                />
                <UInput
                    v-model="search"
                    icon="i-lucide-search"
                    placeholder="Search contacts…"
                    aria-label="Search enrolled contacts"
                    class="w-full sm:w-64"
                />
                <UButton
                    label="Export CSV"
                    icon="i-lucide-download"
                    color="neutral"
                    variant="outline"
                    @click="exportOpen = true"
                />
            </div>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="enrollments.data" :columns="columns">
                <template #contact-cell="{ row }">
                    <Link :href="`/contacts/${row.original.contact.id}`" class="group block">
                        <span class="block font-medium text-highlighted group-hover:underline">
                            {{ row.original.contact.name }}
                        </span>
                        <span class="block font-mono text-xs text-muted">{{ row.original.contact.email }}</span>
                    </Link>
                </template>
                <template #company-cell="{ row }">
                    <Link
                        v-if="row.original.company"
                        :href="`/companies/${row.original.company.id}`"
                        class="hover:underline"
                    >
                        {{ row.original.company.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #owner-cell="{ row }">
                    <div class="flex items-center gap-2">
                        <span>{{ row.original.owner.name }}</span>
                        <StatusBadge v-if="!row.original.owner.active" tone="neutral">Left</StatusBadge>
                    </div>
                </template>
                <template #current_step-cell="{ row }">
                    <span class="tabular-nums">Step {{ row.original.current_step }} of {{ steps.length }}</span>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="enrollmentStatuses[row.original.status].tone">
                        {{ enrollmentStatuses[row.original.status].label }}
                    </StatusBadge>
                    <div v-if="row.original.note" class="mt-1 text-xs text-muted">{{ row.original.note }}</div>
                </template>
                <template #next_step_at-cell="{ row }">
                    <time
                        v-if="row.original.next_step_at"
                        :datetime="row.original.next_step_at"
                        class="text-muted tabular-nums"
                    >
                        {{ formatDateTime(row.original.next_step_at) }}
                    </time>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end gap-1">
                        <UButton
                            label="Steps"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            :aria-label="`Steps for ${row.original.contact.name}`"
                            @click="openPlan(row.original)"
                        />
                        <UButton
                            v-if="canReassign && row.original.status === 'paused' && !row.original.owner.active"
                            label="Reassign"
                            color="neutral"
                            variant="outline"
                            size="xs"
                            :aria-label="`Reassign ${row.original.contact.name}`"
                            @click="openReassign(row.original)"
                        />
                        <UButton
                            v-else-if="row.original.can_unenroll"
                            label="Unenroll"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            :aria-label="`Unenroll ${row.original.contact.name}`"
                            @click="unenroll(row.original)"
                        />
                    </div>
                </template>

                <template #empty>
                    <div v-if="filtered" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No enrollments match these filters.</p>
                        <UButton
                            label="Clear filters"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="clearFilters"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No one is enrolled yet.</p>
                        <UButton
                            v-if="sequenceStatus === 'active'"
                            label="Enroll contacts"
                            icon="i-lucide-user-plus"
                            size="sm"
                            @click="enrollOpen = true"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="enrollments.total" />
        </div>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        :url="`/sequences/${sequence.id}/export`"
        singular="enrollment"
        :count="enrollments.total"
        :filtered="filtered"
        :columns="exportColumns"
    />

    <UModal v-model:open="enrollOpen" title="Enroll contacts" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm id="enroll-form" :state="enrollForm" class="flex flex-col gap-4" @submit="enroll">
                <URadioGroup
                    v-model="enrollForm.source"
                    legend="Add contacts"
                    :items="sourceItems"
                    value-key="value"
                    orientation="horizontal"
                    variant="card"
                />
                <UFormField
                    v-if="enrollForm.source === 'contacts'"
                    label="Contacts"
                    name="contacts"
                    :error="enrollErrors.contacts"
                    :help="
                        skippedContacts > 0
                            ? `${plural(skippedContacts, 'contact')} can't be enrolled and ${skippedContacts === 1 ? 'is' : 'are'} shown disabled.`
                            : undefined
                    "
                >
                    <USelectMenu
                        v-model="enrollForm.contacts"
                        v-model:search-term="contactSearch"
                        ignore-filter
                        :items="contactItems"
                        value-key="value"
                        multiple
                        placeholder="Search by name or email…"
                        class="w-full"
                    />
                </UFormField>
                <template v-else>
                    <UFormField
                        v-if="segments.length > 0"
                        label="Segment"
                        name="segment"
                        :error="enrollErrors.segment_id || enrollErrors.segment"
                        :help="
                            selectedSegment && selectedSegment.skipped > 0
                                ? `${plural(selectedSegment.skipped, 'contact')} will be skipped: already in an active sequence, suppressed, or owned by someone without a connected mailbox.`
                                : undefined
                        "
                    >
                        <USelect v-model="enrollForm.segment" :items="segmentItems" value-key="value" class="w-full" />
                    </UFormField>
                    <p v-else class="text-sm text-muted">
                        No segments yet.
                        <Link href="/lists" class="text-primary hover:underline">Create one in Lists and segments</Link>
                        first.
                    </p>
                </template>
                <UFormField label="Start on" name="start" :error="enrollErrors.start">
                    <UInputDate v-model="enrollStart" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="enrollOpen = false" />
            <UButton
                type="submit"
                form="enroll-form"
                :label="`Enroll ${plural(enrollCount, 'contact')}`"
                :disabled="enrollCount === 0"
                :loading="enrolling"
            />
        </template>
    </UModal>

    <EnrollmentPlan v-model:open="planOpen" :sequence-id="sequence.id" :plan="shownPlan" />

    <UModal
        v-model:open="reassignOpen"
        :title="reassignTarget ? `Reassign ${reassignTarget.contact.name}` : 'Reassign contacts'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <div class="flex flex-col gap-4">
                <p v-if="reassignTarget" class="text-sm text-muted">
                    {{ reassignTarget.contact.name }} gets a new owner. The enrollment resumes at step
                    {{ reassignTarget.current_step }} from the new owner's mailbox, as a new email thread.
                </p>
                <p v-else-if="pausedForDeparture" class="text-sm text-muted">
                    {{ plural(pausedForDeparture.count, 'contact') }} owned by {{ pausedForDeparture.user.name }} get a
                    new owner. Their enrollments resume where they paused, from the new owner's mailbox, as new email
                    threads.
                </p>
                <UFormField label="New owner">
                    <USelect
                        v-model="reassignTo"
                        :items="repItems"
                        value-key="value"
                        placeholder="Choose a rep…"
                        class="w-full"
                    />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="reassignOpen = false" />
            <UButton label="Reassign and resume" :disabled="reassignTo === undefined" @click="reassign" />
        </template>
    </UModal>
</template>
