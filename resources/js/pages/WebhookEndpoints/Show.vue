<script setup lang="ts">
import type { TableColumn, TableRow } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import SecretField from '@/components/SecretField.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { Paginated } from '@/types';

interface Delivery {
    id: number;
    event: string;
    status_code: number | null;
    attempts: number;
    duration_ms: number | null;
    created_at: string;
    delivered_at: string | null;
    next_retry_at: string | null;
    request: { headers: Record<string, string>; body: Record<string, unknown> };
    response: { status: number | null; body: string | null } | null;
}

const props = defineProps<{
    endpoint: {
        id: number;
        name: string;
        url: string;
        events: string[];
        active: boolean;
        secret: string;
        created_at: string;
    };
    events: string[];
    stats: { delivered_24h: number; failed_24h: number; average_ms: number };
    deliveries: Paginated & { data: Delivery[] };
}>();

const confirm = useConfirm();
const active = computed(() => props.endpoint.active);
const selected = ref<Delivery | null>(null);

const { page, perPage, getRowId } = useServerTable({
    url: () => `/settings/webhooks/endpoints/${props.endpoint.id}`,
    page: props.deliveries.page,
    perPage: props.deliveries.per_page,
    sort: '',
    filters: {},
});

const columns: TableColumn<Delivery>[] = [
    { accessorKey: 'event', header: 'Event' },
    { accessorKey: 'status_code', header: 'Status' },
    { accessorKey: 'attempts', header: 'Attempts' },
    { accessorKey: 'duration_ms', header: 'Time' },
    { accessorKey: 'created_at', header: 'Sent' },
    { id: 'actions' },
];

const requestText = computed(() => (selected.value ? JSON.stringify(selected.value.request.body, null, 2) : ''));

function delivered(delivery: Delivery) {
    return delivery.status_code !== null && delivery.status_code < 300;
}

function select(_event: Event, row: TableRow<Delivery>) {
    selected.value = row.original;
}

async function setActive(value: boolean) {
    if (!value) {
        const approved = await confirm({
            title: `Stop sending events to ${props.endpoint.name}?`,
            description: 'Events that happen while sending is off are not queued. They are never delivered here.',
            confirmLabel: 'Stop sending',
        });
        if (!approved) {
            return;
        }
    }

    router.patch(
        `/settings/webhooks/endpoints/${props.endpoint.id}`,
        { name: props.endpoint.name, url: props.endpoint.url, events: props.endpoint.events, active: value },
        { preserveScroll: true },
    );
}

const editOpen = ref(false);
const saving = ref(false);
const editErrors = ref<Record<string, string>>({});
const editForm = ref({ name: '', url: '', events: [] as string[] });
const eventOptions = props.events.map((event) => ({ value: event, label: event }));

function openEdit() {
    editForm.value = { name: props.endpoint.name, url: props.endpoint.url, events: [...props.endpoint.events] };
    editErrors.value = {};
    editOpen.value = true;
}

function saveEndpoint() {
    router.patch(`/settings/webhooks/endpoints/${props.endpoint.id}`, editForm.value, {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (errors) => (editErrors.value = errors),
        onSuccess: () => (editOpen.value = false),
    });
}

async function rotateSecret() {
    const approved = await confirm({
        title: 'Rotate the signing secret?',
        description: `The current secret stops working right away. ${props.endpoint.name} rejects every delivery until you give it the new secret.`,
        confirmLabel: 'Rotate secret',
        color: 'warning',
    });
    if (approved) {
        router.patch(`/settings/webhooks/endpoints/${props.endpoint.id}/secret`, undefined, { preserveScroll: true });
    }
}

function resend(delivery: Delivery) {
    router.post(`/settings/webhooks/deliveries/${delivery.id}/retry`, undefined, { preserveScroll: true });
}

async function destroy() {
    const approved = await confirm({
        title: `Delete ${props.endpoint.name}?`,
        description: "Events stop going to this URL and its delivery history is removed. This can't be undone.",
        confirmLabel: 'Delete endpoint',
    });
    if (approved) {
        router.delete(`/settings/webhooks/endpoints/${props.endpoint.id}`);
    }
}

function sendTest() {
    router.post(`/settings/webhooks/endpoints/${props.endpoint.id}/test`, undefined, { preserveScroll: true });
}
</script>

<template>
    <Head :title="endpoint.name" />

    <PageHeader :title="endpoint.name" :back="{ href: '/settings/webhooks', label: 'Webhooks' }">
        <template #badges>
            <StatusBadge :tone="active ? 'ok' : 'neutral'">{{ active ? 'Active' : 'Disabled' }}</StatusBadge>
        </template>
        <template #meta>
            <div class="mt-1 flex min-w-0 items-center gap-1">
                <span class="min-w-0 font-mono text-sm break-all text-muted" translate="no">{{ endpoint.url }}</span>
                <CopyTextButton :value="endpoint.url" label="Copy URL" />
            </div>
        </template>
        <template #actions>
            <USwitch :model-value="active" label="Send events" class="mr-2" @update:model-value="setActive" />
            <UButton label="Edit endpoint" icon="i-lucide-pencil" color="neutral" variant="outline" @click="openEdit" />
            <UButton
                label="Send test event"
                icon="i-lucide-send"
                color="neutral"
                variant="outline"
                :disabled="!active"
                @click="sendTest"
            />
            <UButton label="Delete" icon="i-lucide-trash-2" color="error" variant="ghost" @click="destroy" />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div class="flex min-w-0 flex-col gap-6 lg:col-span-2">
            <section class="grid grid-cols-1 gap-3 sm:grid-cols-3">
                <StatCard label="Delivered, last 24 hours" :value="formatNumber(stats.delivered_24h)" />
                <div class="rounded-md border border-default bg-default px-4 py-3">
                    <div class="text-[13px] text-muted">Failed, last 24 hours</div>
                    <div
                        class="mt-1.5 text-2xl font-semibold tabular-nums"
                        :class="stats.failed_24h ? 'text-error' : 'text-highlighted'"
                    >
                        {{ formatNumber(stats.failed_24h) }}
                    </div>
                    <div class="mt-0.5 text-xs text-muted">Retried with backoff</div>
                </div>
                <StatCard label="Average response" :value="`${formatNumber(stats.average_ms)} ms`" />
            </section>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex flex-wrap items-baseline justify-between gap-3">
                        <h2 class="text-sm font-semibold text-highlighted">Deliveries</h2>
                        <span class="text-sm text-muted">Select a delivery to see its payload.</span>
                    </div>
                </template>
                <UTable :data="deliveries.data" :columns="columns" :get-row-id="getRowId" :on-select="select">
                    <template #event-cell="{ row }">
                        <span class="font-mono text-[13px] text-highlighted" translate="no">
                            {{ row.original.event }}
                        </span>
                    </template>
                    <template #status_code-cell="{ row }">
                        <StatusBadge v-if="!row.original.attempts" tone="neutral">Queued</StatusBadge>
                        <StatusBadge v-else :tone="delivered(row.original) ? 'ok' : 'danger'">
                            <template v-if="row.original.status_code">{{ row.original.status_code }}</template>
                            <template v-else>No response</template>
                        </StatusBadge>
                    </template>
                    <template #attempts-cell="{ row }">
                        <span class="tabular-nums">{{ row.original.attempts }}</span>
                        <span v-if="row.original.next_retry_at" class="ml-2 text-xs text-muted">
                            Retry {{ formatDateTime(row.original.next_retry_at) }}
                        </span>
                    </template>
                    <template #duration_ms-cell="{ row }">
                        <span v-if="row.original.duration_ms !== null" class="text-muted tabular-nums">{{
                            `${formatNumber(row.original.duration_ms)} ms`
                        }}</span>
                    </template>
                    <template #created_at-cell="{ row }">
                        <span class="text-muted tabular-nums">{{ formatDateTime(row.original.created_at) }}</span>
                    </template>
                    <template #actions-cell="{ row }">
                        <div class="flex justify-end">
                            <UButton
                                label="Resend"
                                icon="i-lucide-rotate-cw"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Resend delivery ${row.original.id}`"
                                @click.stop="resend(row.original)"
                            />
                        </div>
                    </template>
                    <template #empty>
                        <div class="flex flex-col items-center gap-3 text-sm text-muted">
                            <p>No deliveries yet. Send a test event to check the endpoint responds.</p>
                            <UButton
                                label="Send test event"
                                icon="i-lucide-send"
                                color="neutral"
                                variant="outline"
                                :disabled="!active"
                                @click="sendTest"
                            />
                        </div>
                    </template>
                </UTable>
                <TablePagination v-model:page="page" v-model:per-page="perPage" :total="deliveries.total" />
            </UCard>
        </div>

        <UCard class="self-start">
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Settings</h2>
            </template>
            <dl class="flex flex-col gap-5 text-sm">
                <div>
                    <dt class="text-muted">Events</dt>
                    <dd class="mt-2 flex flex-wrap gap-1.5">
                        <UBadge
                            v-for="event in endpoint.events"
                            :key="event"
                            color="neutral"
                            variant="outline"
                            class="font-mono font-normal"
                            translate="no"
                        >
                            {{ event }}
                        </UBadge>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Signing secret</dt>
                    <dd class="mt-1">
                        <SecretField :value="endpoint.secret" label="Signing secret" />
                        <p class="mt-2 text-xs text-muted">
                            Each request carries a <code translate="no">Waystation-Signature</code> header: an
                            HMAC-SHA256 of the timestamp and body, keyed with this secret.
                        </p>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Retries</dt>
                    <dd class="mt-1">Failed deliveries retry with backoff. You can resend any delivery by hand.</dd>
                </div>
                <div>
                    <dt class="text-muted">Created</dt>
                    <dd class="mt-1 tabular-nums">{{ formatDateTime(endpoint.created_at) }}</dd>
                </div>
            </dl>
            <template #footer>
                <UButton
                    label="Rotate secret"
                    icon="i-lucide-key-round"
                    color="neutral"
                    variant="outline"
                    @click="rotateSecret"
                />
            </template>
        </UCard>
    </div>

    <USlideover
        :open="selected !== null"
        :title="selected ? `Delivery ${selected.id}` : 'Delivery'"
        :description="selected ? selected.event : ''"
        :ui="{ content: 'sm:max-w-xl', footer: 'justify-end' }"
        @update:open="selected = null"
    >
        <template #body>
            <div v-if="selected" class="flex flex-col gap-6">
                <div class="flex flex-wrap items-center gap-3 text-sm">
                    <StatusBadge v-if="!selected.attempts" tone="neutral">Queued</StatusBadge>
                    <StatusBadge v-else :tone="delivered(selected) ? 'ok' : 'danger'">
                        {{ delivered(selected) ? 'Delivered' : 'Failed' }}
                    </StatusBadge>
                    <span class="text-muted tabular-nums">
                        {{ plural(selected.attempts, 'attempt') }}
                        <template v-if="selected.duration_ms !== null"
                            >, {{ `${formatNumber(selected.duration_ms)} ms` }}</template
                        >
                    </span>
                    <span v-if="selected.next_retry_at" class="text-muted">
                        Next retry {{ formatDateTime(selected.next_retry_at) }}
                    </span>
                </div>

                <section>
                    <h3 class="text-sm font-medium text-highlighted">Request headers</h3>
                    <dl
                        class="mt-2 divide-y divide-default rounded-md border border-default font-mono text-xs"
                        translate="no"
                    >
                        <div
                            v-for="(value, header) in selected.request.headers"
                            :key="header"
                            class="grid grid-cols-1 gap-1 px-3 py-1.5 sm:grid-cols-[11rem_1fr] sm:gap-3"
                        >
                            <dt class="text-muted">{{ header }}</dt>
                            <dd class="break-all">{{ value }}</dd>
                        </div>
                    </dl>
                </section>

                <section>
                    <div class="flex items-center justify-between">
                        <h3 class="text-sm font-medium text-highlighted">Request body</h3>
                        <CopyTextButton :value="requestText" label="Copy body" />
                    </div>
                    <pre
                        class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed"
                        translate="no"
                        >{{ requestText }}</pre>
                </section>

                <section>
                    <h3 class="text-sm font-medium text-highlighted">Response</h3>
                    <pre
                        v-if="selected.response"
                        class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed"
                        translate="no"
                        >{{ selected.response.status || 'No response' }}&#10;{{ selected.response.body }}</pre>
                    <p v-else class="mt-2 text-sm text-muted">The endpoint did not respond.</p>
                </section>
            </div>
        </template>
        <template #footer>
            <UButton label="Close" color="neutral" variant="ghost" @click="selected = null" />
            <UButton v-if="selected" label="Resend" icon="i-lucide-rotate-cw" @click="resend(selected)" />
        </template>
    </USlideover>

    <UModal v-model:open="editOpen" title="Edit endpoint" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm id="endpoint-form" :state="editForm" class="flex flex-col gap-5" @submit="saveEndpoint">
                <UFormField label="Name" name="name" required :error="editErrors.name">
                    <UInput v-model="editForm.name" class="w-full" autocomplete="off" />
                </UFormField>
                <UFormField label="URL" name="url" required :error="editErrors.url">
                    <UInput
                        v-model="editForm.url"
                        type="url"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                        :ui="{ base: 'font-mono' }"
                    />
                </UFormField>
                <UFormField label="Events" name="events" required :error="editErrors.events">
                    <UCheckboxGroup v-model="editForm.events" :items="eventOptions" :ui="{ label: 'font-mono' }" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="editOpen = false" />
            <UButton type="submit" form="endpoint-form" label="Save endpoint" :loading="saving" />
        </template>
    </UModal>
</template>
