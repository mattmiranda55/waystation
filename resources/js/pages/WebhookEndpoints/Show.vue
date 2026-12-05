<script setup lang="ts">
import type { TableColumn, TableRow } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import TablePagination from '@/components/TablePagination.vue';
import { formatDateTime, formatNumber } from '@/lib/format';
import type { Paginated } from '@/types';

interface Delivery {
    id: number;
    event: string;
    status_code: number | null;
    attempts: number;
    duration_ms: number;
    created_at: string;
    delivered_at: string | null;
    next_retry_at: string | null;
    request: { headers: Record<string, string>; body: Record<string, unknown> };
    response: { status: number; body: string } | null;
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
    stats: { delivered_24h: number; failed_24h: number; average_ms: number };
    deliveries: Paginated & { data: Delivery[] };
}>();

const active = ref(props.endpoint.active);
const secretVisible = ref(false);
const page = ref(props.deliveries.page);
const perPage = ref(props.deliveries.per_page);
const selected = ref<Delivery | null>(null);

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

watch([page, perPage], () => {
    router.get(
        `/settings/webhooks/endpoints/${props.endpoint.id}`,
        { page: page.value, per_page: perPage.value },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});

function select(_event: Event, row: TableRow<Delivery>) {
    selected.value = row.original;
}
</script>

<template>
    <Head :title="endpoint.name" />

    <PageHeader :title="endpoint.name" :back="{ href: '/settings/webhooks', label: 'Webhooks' }">
        <template #badges>
            <StatusBadge :tone="active ? 'ok' : 'neutral'">{{ active ? 'Active' : 'Disabled' }}</StatusBadge>
        </template>
        <template #meta>
            <div class="mt-1 flex items-center gap-1">
                <span class="font-mono text-sm text-muted">{{ endpoint.url }}</span>
                <CopyTextButton :value="endpoint.url" label="Copy URL" />
            </div>
        </template>
        <template #actions>
            <USwitch v-model="active" label="Send events" class="mr-2" />
            <UButton label="Edit endpoint" icon="i-lucide-pencil" color="neutral" variant="outline" />
            <UButton label="Send test event" icon="i-lucide-send" color="neutral" variant="outline" />
        </template>
    </PageHeader>

    <div class="grid gap-6 lg:grid-cols-3">
        <div class="flex min-w-0 flex-col gap-6 lg:col-span-2">
            <section class="grid grid-cols-3 gap-3">
                <StatCard label="Delivered, last 24 hours" :value="formatNumber(stats.delivered_24h)" />
                <StatCard
                    label="Failed, last 24 hours"
                    :value="formatNumber(stats.failed_24h)"
                    hint="Retried with backoff"
                />
                <StatCard label="Average response" :value="`${stats.average_ms} ms`" />
            </section>

            <section class="flex flex-col gap-3">
                <div class="flex items-baseline justify-between gap-3">
                    <h2 class="font-semibold text-highlighted">Deliveries</h2>
                    <span class="text-sm text-muted">Select a delivery to see its payload.</span>
                </div>
                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable
                        :data="deliveries.data"
                        :columns="columns"
                        :on-select="select"
                        :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
                    >
                        <template #event-cell="{ row }">
                            <span class="font-mono text-[13px] text-highlighted">{{ row.original.event }}</span>
                        </template>
                        <template #status_code-cell="{ row }">
                            <StatusBadge :tone="delivered(row.original) ? 'ok' : 'danger'">
                                <template v-if="row.original.status_code">{{ row.original.status_code }}</template>
                                <template v-else>No response</template>
                            </StatusBadge>
                        </template>
                        <template #attempts-cell="{ row }">
                            <span class="tabular-nums">{{ row.original.attempts }}</span>
                            <span v-if="row.original.next_retry_at" class="ml-2 text-xs text-muted">
                                retry {{ formatDateTime(row.original.next_retry_at) }}
                            </span>
                        </template>
                        <template #duration_ms-cell="{ row }">
                            <span class="text-muted tabular-nums">{{ formatNumber(row.original.duration_ms) }} ms</span>
                        </template>
                        <template #created_at-cell="{ row }">
                            <span class="text-muted tabular-nums">{{ formatDateTime(row.original.created_at) }}</span>
                        </template>
                        <template #actions-cell>
                            <div class="flex justify-end">
                                <UButton
                                    label="Resend"
                                    icon="i-lucide-rotate-cw"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    @click.stop
                                />
                            </div>
                        </template>
                    </UTable>
                    <TablePagination v-model:page="page" v-model:per-page="perPage" :total="deliveries.total" />
                </div>
            </section>
        </div>

        <UCard class="self-start">
            <template #header>
                <h2 class="font-semibold text-highlighted">Settings</h2>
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
                        >
                            {{ event }}
                        </UBadge>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Signing secret</dt>
                    <dd class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                        <span class="min-w-0 flex-1 truncate font-mono text-xs">
                            {{ secretVisible ? endpoint.secret : `${'•'.repeat(20)}${endpoint.secret.slice(-4)}` }}
                        </span>
                        <UButton
                            :icon="secretVisible ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            :aria-label="secretVisible ? 'Hide secret' : 'Reveal secret'"
                            @click="secretVisible = !secretVisible"
                        />
                        <CopyTextButton :value="endpoint.secret" label="Copy secret" />
                    </dd>
                    <p class="mt-2 text-xs text-muted">
                        Each request carries a Waystation-Signature header: an HMAC-SHA256 of the timestamp and body,
                        keyed with this secret.
                    </p>
                </div>
                <div>
                    <dt class="text-muted">Retries</dt>
                    <dd class="mt-1">Failed deliveries retry with backoff. You can resend any delivery by hand.</dd>
                </div>
                <div>
                    <dt class="text-muted">Created</dt>
                    <dd class="mt-1 tabular-nums">{{ formatDateTime(endpoint.created_at) }}</dd>
                </div>
                <UButton
                    label="Rotate secret"
                    icon="i-lucide-key-round"
                    color="neutral"
                    variant="outline"
                    class="self-start"
                />
            </dl>
        </UCard>
    </div>

    <USlideover
        :open="selected !== null"
        :title="selected ? `Delivery ${selected.id}` : 'Delivery'"
        :description="selected ? selected.event : ''"
        :ui="{ content: 'sm:max-w-xl' }"
        @update:open="selected = null"
    >
        <template #body>
            <div v-if="selected" class="flex flex-col gap-6">
                <div class="flex flex-wrap items-center gap-3 text-sm">
                    <StatusBadge :tone="delivered(selected) ? 'ok' : 'danger'">
                        {{ delivered(selected) ? 'Delivered' : 'Failed' }}
                    </StatusBadge>
                    <span class="text-muted">
                        {{ selected.attempts }} {{ selected.attempts === 1 ? 'attempt' : 'attempts' }},
                        {{ formatNumber(selected.duration_ms) }} ms
                    </span>
                    <span v-if="selected.next_retry_at" class="text-muted">
                        Next retry {{ formatDateTime(selected.next_retry_at) }}
                    </span>
                </div>

                <section>
                    <h3 class="text-sm font-medium text-highlighted">Request headers</h3>
                    <dl class="mt-2 divide-y divide-default rounded-md border border-default font-mono text-xs">
                        <div
                            v-for="(value, header) in selected.request.headers"
                            :key="header"
                            class="grid grid-cols-[11rem_1fr] gap-3 px-3 py-1.5"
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
                    <pre class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed">{{
                        requestText
                    }}</pre>
                </section>

                <section>
                    <h3 class="text-sm font-medium text-highlighted">Response</h3>
                    <pre
                        v-if="selected.response"
                        class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed"
                        >{{ selected.response.status }}&#10;{{ selected.response.body }}</pre>
                    <p v-else class="mt-2 text-sm text-muted">The endpoint did not respond.</p>
                </section>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Close" color="neutral" variant="ghost" @click="selected = null" />
                <UButton label="Resend" icon="i-lucide-rotate-cw" />
            </div>
        </template>
    </USlideover>
</template>
