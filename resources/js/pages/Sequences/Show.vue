<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { enrollmentStatuses, formatDateTime, formatNumber, formatPercent, sequenceStatuses } from '@/lib/format';
import type { EnrollmentStatus, Paginated, SequenceStatus } from '@/types';

interface StepSummary {
    position: number;
    type: 'email' | 'task';
    label: string;
    sent: number;
    opened: number | null;
    replied: number | null;
}

interface Enrollment {
    id: number;
    contact: { id: number; name: string; email: string };
    company: { id: number; name: string } | null;
    enrolled_by: { id: number; name: string; active: boolean };
    current_step: number;
    status: EnrollmentStatus;
    note: string | null;
    next_step_at: string | null;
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
    };
    stats: { enrolled: number; active: number; replied: number; bounced: number; finished: number };
    steps: StepSummary[];
    pausedForDeparture: { user: { id: number; name: string }; count: number } | null;
    filters: { status: StatusFilter; search: string };
    enrollments: Paginated & { data: Enrollment[] };
    mailbox: string;
    segments: { id: number; name: string; contacts: number }[];
    contactOptions: { id: number; name: string; email: string }[];
    reps: { id: number; name: string }[];
}>();

const status = ref(props.filters.status);
const search = ref(props.filters.search);
const page = ref(props.enrollments.page);
const perPage = ref(props.enrollments.per_page);

const statusItems = [
    { value: 'all', label: 'All statuses' },
    ...(Object.keys(enrollmentStatuses) as EnrollmentStatus[]).map((value) => ({
        value,
        label: enrollmentStatuses[value].label,
    })),
];

const rows = computed(() =>
    props.enrollments.data.filter((enrollment) => status.value === 'all' || enrollment.status === status.value),
);

const columns: TableColumn<Enrollment>[] = [
    { id: 'contact', header: 'Contact' },
    { id: 'company', header: 'Company' },
    { id: 'enrolled_by', header: 'Enrolled by' },
    { accessorKey: 'current_step', header: 'Step' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'next_step_at', header: 'Next step' },
    { id: 'actions', header: '' },
];

let searchTimer: ReturnType<typeof setTimeout>;
watch(search, () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(applyFilters, 300);
});
watch([status, page, perPage], applyFilters);

function applyFilters() {
    const query = { status: status.value, search: search.value, page: page.value, per_page: perPage.value };

    router.get(`/sequences/${props.sequence.id}`, query, { preserveState: true, preserveScroll: true, replace: true });
}

function rate(part: number | null, whole: number) {
    if (part === null || whole === 0) {
        return '';
    }

    return formatPercent(part / whole);
}

const enrollOpen = ref(false);
const enrollSource = ref<'contacts' | 'segment'>('contacts');
const enrollContacts = ref<number[]>([]);
const enrollSegment = ref(props.segments[0].id);
const enrollStart = ref('2026-12-07');

const sourceItems = [
    { value: 'contacts', label: 'Pick contacts' },
    { value: 'segment', label: 'From a segment' },
];

const contactItems = computed(() =>
    props.contactOptions.map((contact) => ({ value: contact.id, label: contact.name, description: contact.email })),
);
const segmentItems = computed(() =>
    props.segments.map((segment) => ({
        value: segment.id,
        label: segment.name,
        description: `${formatNumber(segment.contacts)} contacts`,
    })),
);

const reassignOpen = ref(false);
const reassignTo = ref(props.reps[0].id);
const repItems = computed(() => props.reps.map((rep) => ({ value: rep.id, label: rep.name })));
</script>

<template>
    <Head :title="sequence.name" />

    <PageHeader :title="sequence.name" :back="{ href: '/sequences', label: 'Sequences' }">
        <template #badges>
            <StatusBadge :tone="sequenceStatuses[sequence.status].tone">
                {{ sequenceStatuses[sequence.status].label }}
            </StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                {{ sequence.steps_count }} steps. Owned by {{ sequence.owner.name }}, created
                {{ formatDateTime(sequence.created_at) }}.
            </p>
        </template>
        <template #actions>
            <UButton
                label="Edit steps"
                icon="i-lucide-pencil"
                color="neutral"
                variant="outline"
                :to="`/sequences/${sequence.id}/edit`"
            />
            <UButton label="Pause sequence" icon="i-lucide-pause" color="neutral" variant="outline" />
            <UButton label="Enroll contacts" icon="i-lucide-user-plus" @click="enrollOpen = true" />
        </template>
    </PageHeader>

    <UAlert
        v-if="pausedForDeparture"
        color="warning"
        variant="subtle"
        icon="i-lucide-user-x"
        :title="`${pausedForDeparture.count} enrollments are paused because ${pausedForDeparture.user.name} left`"
        description="Their emails would have sent from a mailbox that's no longer connected. Reassign them to another rep to resume."
        :actions="[
            { label: 'Reassign enrollments', color: 'warning', variant: 'solid', onClick: () => (reassignOpen = true) },
        ]"
    />

    <section class="grid grid-cols-2 gap-3 md:grid-cols-5">
        <StatCard label="Enrolled" :value="formatNumber(stats.enrolled)" />
        <StatCard label="Active" :value="formatNumber(stats.active)" />
        <StatCard
            label="Replied"
            :value="formatNumber(stats.replied)"
            :hint="formatPercent(stats.replied / stats.enrolled)"
            swatch="bg-success"
        />
        <StatCard
            label="Bounced"
            :value="formatNumber(stats.bounced)"
            :hint="formatPercent(stats.bounced / stats.enrolled)"
            swatch="bg-error"
        />
        <StatCard
            label="Finished"
            :value="formatNumber(stats.finished)"
            :hint="`${formatPercent(stats.finished / stats.enrolled)} with no reply`"
        />
    </section>

    <UCard title="Steps" :ui="{ body: 'p-0 sm:p-0' }">
        <table class="w-full text-sm">
            <thead class="bg-elevated/60 text-xs text-highlighted">
                <tr>
                    <th class="px-4 py-2 text-left font-semibold">Step</th>
                    <th class="px-4 py-2 text-right font-semibold">Sent or created</th>
                    <th class="px-4 py-2 text-right font-semibold">Opened</th>
                    <th class="px-4 py-2 text-right font-semibold">Replied</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-default">
                <tr v-for="step in steps" :key="step.position">
                    <td class="px-4 py-3">
                        <div class="flex items-center gap-2">
                            <span class="w-5 text-muted tabular-nums">{{ step.position }}</span>
                            <UIcon
                                :name="step.type === 'email' ? 'i-lucide-mail' : 'i-lucide-list-checks'"
                                class="size-4 text-muted"
                            />
                            <span class="text-highlighted">{{ step.label }}</span>
                        </div>
                    </td>
                    <td class="px-4 py-3 text-right tabular-nums">{{ formatNumber(step.sent) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums">
                        <template v-if="step.opened !== null">
                            {{ formatNumber(step.opened) }}
                            <span class="text-xs text-muted">{{ rate(step.opened, step.sent) }}</span>
                        </template>
                        <span v-else class="text-dimmed">Task</span>
                    </td>
                    <td class="px-4 py-3 text-right tabular-nums">
                        <template v-if="step.replied !== null">
                            {{ formatNumber(step.replied) }}
                            <span class="text-xs text-muted">{{ rate(step.replied, step.sent) }}</span>
                        </template>
                        <span v-else class="text-dimmed">Task</span>
                    </td>
                </tr>
            </tbody>
        </table>
    </UCard>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-lg font-semibold text-highlighted">Enrollments</h2>
            <div class="flex flex-wrap items-center gap-2">
                <USelect v-model="status" :items="statusItems" value-key="value" class="w-40" />
                <UInput v-model="search" icon="i-lucide-search" placeholder="Search contacts" class="w-full sm:w-64" />
            </div>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="rows"
                :columns="columns"
                empty="No enrollments match these filters."
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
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
                    <span v-else class="text-dimmed">None</span>
                </template>
                <template #enrolled_by-cell="{ row }">
                    <span :class="row.original.enrolled_by.active ? '' : 'text-muted line-through'">
                        {{ row.original.enrolled_by.name }}
                    </span>
                </template>
                <template #current_step-cell="{ row }">
                    <span class="tabular-nums">{{ row.original.current_step }} of {{ sequence.steps_count }}</span>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="enrollmentStatuses[row.original.status].tone">
                        {{ enrollmentStatuses[row.original.status].label }}
                    </StatusBadge>
                    <div v-if="row.original.note" class="mt-1 text-xs text-muted">{{ row.original.note }}</div>
                </template>
                <template #next_step_at-cell="{ row }">
                    <span v-if="row.original.next_step_at" class="text-muted tabular-nums">
                        {{ formatDateTime(row.original.next_step_at) }}
                    </span>
                    <span v-else class="text-dimmed">None</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UButton
                            v-if="row.original.status === 'paused' && !row.original.enrolled_by.active"
                            label="Reassign"
                            color="neutral"
                            variant="outline"
                            size="xs"
                            @click="reassignOpen = true"
                        />
                        <UButton
                            v-else-if="row.original.status === 'active'"
                            label="Unenroll"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                        />
                    </div>
                </template>
            </UTable>
            <TablePagination v-model:page="page" v-model:per-page="perPage" :total="enrollments.total" />
        </div>
    </section>

    <UModal v-model:open="enrollOpen" title="Enroll contacts">
        <template #body>
            <div class="flex flex-col gap-4">
                <URadioGroup
                    v-model="enrollSource"
                    :items="sourceItems"
                    value-key="value"
                    orientation="horizontal"
                    variant="card"
                />
                <UFormField v-if="enrollSource === 'contacts'" label="Contacts">
                    <USelectMenu
                        v-model="enrollContacts"
                        :items="contactItems"
                        value-key="value"
                        multiple
                        placeholder="Search by name or email"
                        class="w-full"
                    />
                </UFormField>
                <UFormField v-else label="Segment" help="Contacts already in another active sequence are skipped.">
                    <USelect v-model="enrollSegment" :items="segmentItems" value-key="value" class="w-full" />
                </UFormField>
                <UFormField label="Start on">
                    <UInput v-model="enrollStart" type="date" />
                </UFormField>
                <div class="rounded-md border border-default bg-elevated/40 px-3 py-2.5 text-sm">
                    <div class="text-xs text-muted">Sends from</div>
                    <div class="font-mono text-[13px] text-highlighted">{{ mailbox }}</div>
                </div>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="enrollOpen = false" />
                <UButton
                    :label="enrollSource === 'contacts' ? `Enroll ${enrollContacts.length} contacts` : 'Enroll segment'"
                    @click="enrollOpen = false"
                />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="reassignOpen" title="Reassign enrollments">
        <template #body>
            <div class="flex flex-col gap-4">
                <p v-if="pausedForDeparture" class="text-sm text-muted">
                    {{ pausedForDeparture.count }} enrollments from {{ pausedForDeparture.user.name }} will resume from
                    the new rep's mailbox, starting at the step where they paused.
                </p>
                <UFormField label="New rep">
                    <USelect v-model="reassignTo" :items="repItems" value-key="value" class="w-full" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="reassignOpen = false" />
                <UButton label="Reassign and resume" @click="reassignOpen = false" />
            </div>
        </template>
    </UModal>
</template>
