<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import DripPathPreview, { type DripPath } from '@/components/DripPathPreview.vue';
import DripStatusBadge, { type DripStatus } from '@/components/DripStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { deliveryStatuses, startTypes, timing, type DelayUnit, type DeliveryStatus, type StartType } from '@/lib/drips';
import { formatDateTime, formatNumber, formatPercent, plural, ratio } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';
import { describeRules, type Field, type Rules } from '@/lib/rules';
import type { Tone } from '@/types';

interface Stats {
    sent: number;
    skipped: number;
    failed: number;
    bounced: number;
    opened: number;
    clicked: number;
    unsubscribed: number;
}

interface EmailStats extends Stats {
    id: number;
    subject: string;
    delay_amount: number;
    delay_unit: DelayUnit;
    delay_minutes: number;
    condition: Rules | null;
    variants: (Stats & { variant: 'matched' | 'default'; subject: string })[];
}

type Row = Stats & {
    key: string;
    position: number | null;
    title: string;
    timing: string | null;
    variant: 'matched' | 'default' | null;
};

interface Delivery {
    id: number;
    email: string;
    subject: string;
    status: DeliveryStatus;
    detail: string | null;
    sent_at: string | null;
    body_id: number | null;
}

const props = defineProps<{
    drip: {
        id: number;
        name: string;
        status: DripStatus;
        locked: boolean;
        start_type: StartType;
        started_at: string | null;
        paused_at: string | null;
        list: { id: number; name: string } | null;
        subscription_type: { id: number; name: string } | null;
    };
    emails: EmailStats[];
    total: Stats;
    enrollments: { active: number; finished: number; left: number; removed: number };
    recent: Delivery[];
    fields: Field[];
    contactOptions?: { id: number; name: string; email: string }[];
    path?: DripPath | null;
}>();

const previewOpen = ref(false);

const canManage = useCanManageMarketing();
const errors = ref<Record<string, string>>({});

function rate(part: number, whole: number) {
    const value = ratio(part, whole);
    return value === null ? '–' : formatPercent(value);
}

const right = { class: { th: 'text-right', td: 'text-right' } };

const rows = computed(() =>
    props.emails.flatMap((email, index): Row[] => [
        {
            ...email,
            key: `email-${email.id}`,
            position: index + 1,
            title: email.condition ? `If ${describeRules(email.condition, props.fields)}` : email.subject,
            timing: timing(props.drip.start_type, email.delay_amount, email.delay_unit, email.delay_minutes),
            variant: null,
        },
        ...email.variants.map((variant) => ({
            ...variant,
            key: `email-${email.id}-${variant.variant}`,
            position: null,
            title: variant.subject,
            timing: null,
        })),
    ]),
);

const emailColumns: TableColumn<Row>[] = [
    { id: 'position', header: '#' },
    { accessorKey: 'subject', header: 'Email' },
    { accessorKey: 'sent', header: 'Sent', meta: right },
    { accessorKey: 'opened', header: 'Open rate', meta: right },
    { accessorKey: 'clicked', header: 'Click rate', meta: right },
    { accessorKey: 'unsubscribed', header: 'Unsubscribed', meta: right },
    { accessorKey: 'bounced', header: 'Bounced', meta: right },
    { accessorKey: 'skipped', header: 'Skipped', meta: right },
];

const deliveryColumns: TableColumn<Delivery>[] = [
    { accessorKey: 'email', header: 'Recipient' },
    { accessorKey: 'subject', header: 'Email' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'sent_at', header: 'Sent' },
];

function pause() {
    router.post(
        `/drip-campaigns/${props.drip.id}/pause`,
        {},
        { preserveScroll: true, onError: (e) => (errors.value = e) },
    );
}

const archiveOpen = ref(false);
const archiving = ref(false);
const inProgress = ref<'finish' | 'end' | undefined>(undefined);
const inProgressChoices = [
    { label: 'Let them finish', value: 'finish' },
    { label: 'Stop their emails now', value: 'end' },
];

function archive() {
    router.post(
        `/drip-campaigns/${props.drip.id}/archive`,
        { in_progress: props.enrollments.active === 0 ? 'finish' : inProgress.value },
        {
            preserveScroll: true,
            onStart: () => (archiving.value = true),
            onFinish: () => (archiving.value = false),
            onSuccess: () => (archiveOpen.value = false),
            onError: (e) => (errors.value = e),
        },
    );
}

function resume() {
    router.delete(`/drip-campaigns/${props.drip.id}/pause`, {
        preserveScroll: true,
        onError: (e) => (errors.value = e),
    });
}
</script>

<template>
    <Head :title="drip.name" />

    <PageHeader :title="drip.name" :back="{ href: '/drip-campaigns', label: 'Drip campaigns' }">
        <template #badges>
            <DripStatusBadge :status="drip.status" :locked="drip.locked" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                {{ startTypes[drip.start_type].label }}
                <template v-if="drip.list">
                    · <Link :href="`/lists/${drip.list.id}`" class="hover:underline">{{ drip.list.name }}</Link>
                </template>
                <template v-if="drip.subscription_type"> · {{ drip.subscription_type.name }}</template>
                <template v-if="drip.started_at"> · Started {{ formatDateTime(drip.started_at) }}</template>
                <template v-if="drip.paused_at"> · Paused {{ formatDateTime(drip.paused_at) }}</template>
            </p>
        </template>
        <template #actions>
            <UButton
                label="Preview a contact"
                icon="i-lucide-user-search"
                color="neutral"
                variant="outline"
                @click="previewOpen = true"
            />
            <template v-if="canManage">
                <UButton
                    v-if="drip.status === 'running'"
                    label="Pause"
                    icon="i-lucide-pause"
                    color="neutral"
                    variant="outline"
                    @click="pause"
                />
                <UButton
                    v-if="drip.status === 'paused'"
                    label="Resume"
                    icon="i-lucide-play"
                    color="neutral"
                    variant="outline"
                    @click="resume"
                />
                <UButton
                    v-if="drip.status === 'running' || drip.status === 'paused'"
                    label="Archive"
                    icon="i-lucide-archive"
                    color="neutral"
                    variant="outline"
                    @click="archiveOpen = true"
                />
                <UButton
                    v-if="drip.status !== 'archived'"
                    :to="`/drip-campaigns/${drip.id}/edit`"
                    label="Edit"
                    icon="i-lucide-pencil"
                />
            </template>
        </template>
    </PageHeader>

    <UAlert
        v-if="errors.pause"
        class="mb-6"
        color="error"
        variant="subtle"
        icon="i-lucide-circle-x"
        :title="errors.pause"
    />

    <div class="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-5">
        <StatCard label="In progress" :value="formatNumber(enrollments.active)" />
        <StatCard label="Finished" :value="formatNumber(enrollments.finished)" />
        <StatCard
            label="Left the list"
            :value="formatNumber(enrollments.left)"
            :hint="enrollments.removed ? `${formatNumber(enrollments.removed)} removed` : undefined"
        />
        <StatCard label="Emails sent" :value="formatNumber(total.sent)" />
        <StatCard
            label="Open rate"
            :value="rate(total.opened, total.sent)"
            :hint="`Click rate ${rate(total.clicked, total.sent)}`"
        />
    </div>

    <section class="mb-6">
        <h2 class="mb-3 text-sm font-semibold text-highlighted">Emails</h2>
        <div class="overflow-x-auto rounded-md border border-default bg-default">
            <UTable :data="rows" :columns="emailColumns" :get-row-id="(row: Row) => row.key">
                <template #position-cell="{ row }">
                    <span v-if="row.original.position" class="tabular-nums text-muted">{{
                        row.original.position
                    }}</span>
                </template>
                <template #subject-cell="{ row }">
                    <div v-if="row.original.variant" class="flex items-center gap-3 border-l-2 border-default pl-3">
                        <UBadge
                            :label="row.original.variant === 'matched' ? 'Matches' : 'Default'"
                            :color="row.original.variant === 'matched' ? 'primary' : 'neutral'"
                            variant="subtle"
                            size="sm"
                            class="w-18 shrink-0 justify-center"
                        />
                        <span class="text-highlighted">{{ row.original.title }}</span>
                    </div>
                    <template v-else>
                        <div class="font-medium text-highlighted">{{ row.original.title }}</div>
                        <div class="text-xs text-muted">{{ row.original.timing }}</div>
                    </template>
                </template>
                <template #sent-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.sent) }}</span>
                </template>
                <template #opened-cell="{ row }">
                    <span class="tabular-nums">{{ rate(row.original.opened, row.original.sent) }}</span>
                </template>
                <template #clicked-cell="{ row }">
                    <span class="tabular-nums">{{ rate(row.original.clicked, row.original.sent) }}</span>
                </template>
                <template #unsubscribed-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.unsubscribed) }}</span>
                </template>
                <template #bounced-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.bounced) }}</span>
                </template>
                <template #skipped-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.skipped) }}</span>
                </template>
                <template #empty>
                    <p class="py-6 text-center text-sm text-muted">This drip campaign has no emails.</p>
                </template>
            </UTable>
        </div>
    </section>

    <section>
        <h2 class="mb-3 text-sm font-semibold text-highlighted">Recent deliveries</h2>
        <div class="overflow-x-auto rounded-md border border-default bg-default">
            <UTable :data="recent" :columns="deliveryColumns">
                <template #subject-cell="{ row }">
                    <a
                        v-if="row.original.body_id && row.original.sent_at"
                        :href="`/drip-campaigns/${drip.id}/deliveries/${row.original.id}`"
                        target="_blank"
                        rel="noopener"
                        class="text-muted hover:text-highlighted hover:underline"
                    >
                        {{ row.original.subject }}
                    </a>
                    <span v-else class="text-muted">{{ row.original.subject }}</span>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="deliveryStatuses[row.original.status].tone">
                        {{ deliveryStatuses[row.original.status].label }}
                    </StatusBadge>
                    <div v-if="row.original.detail" class="mt-1 text-xs text-muted">{{ row.original.detail }}</div>
                </template>
                <template #sent_at-cell="{ row }">
                    <span v-if="row.original.sent_at" class="tabular-nums">{{
                        formatDateTime(row.original.sent_at)
                    }}</span>
                </template>
                <template #empty>
                    <p class="py-6 text-center text-sm text-muted">Nothing sent yet.</p>
                </template>
            </UTable>
        </div>
    </section>

    <DripPathPreview
        v-model:open="previewOpen"
        :options="contactOptions"
        :path="path"
        :list-name="drip.list?.name"
        :drip-id="drip.id"
    />

    <UModal v-model:open="archiveOpen" :title="`Archive ${drip.name}?`" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-3">
                <p class="text-sm text-muted">
                    Nobody new joins it, and it can't be changed after this. Its reports stay.
                </p>
                <URadioGroup
                    v-if="enrollments.active > 0"
                    v-model="inProgress"
                    :items="inProgressChoices"
                    value-key="value"
                    variant="card"
                    :legend="`${plural(enrollments.active, 'contact')} in progress`"
                    :ui="{ legend: 'mb-2 text-sm font-medium text-highlighted' }"
                />
                <p v-if="errors.in_progress" class="text-sm text-error">{{ errors.in_progress }}</p>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="archiveOpen = false" />
            <UButton label="Archive drip campaign" :loading="archiving" @click="archive" />
        </template>
    </UModal>
</template>
