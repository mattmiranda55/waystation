<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatDateTime, formatNumber } from '@/lib/format';
import type { Tone } from '@/types';

type RecordStatus = 'verified' | 'pending' | 'failed';
type Purpose = 'dkim' | 'mail_from' | 'spf' | 'dmarc';
type MailboxStatus = 'connected' | 'needs_reconnect' | 'not_connected';

interface DnsRecord {
    purpose: Purpose;
    type: 'CNAME' | 'MX' | 'TXT';
    name: string;
    value: string;
    status: RecordStatus;
    found?: string;
}

interface Domain {
    id: number;
    domain: string;
    status: 'verified' | 'pending';
    checked_at: string;
    verified_at: string | null;
    campaigns_sent: number;
    records: DnsRecord[];
}

interface Mailbox {
    id: number;
    name: string;
    email: string;
    status: MailboxStatus;
    daily_limit: number;
    sent_today: number;
}

const props = defineProps<{
    domains: Domain[];
    microsoft: {
        tenant_name: string;
        tenant_id: string;
        consent: { granted: boolean; granted_at: string; granted_by: string };
        domains: { domain: string; default: boolean }[];
        mailboxes: Mailbox[];
    };
}>();

const selectedId = ref(props.domains[0].id);
const selected = computed(() => props.domains.find((domain) => domain.id === selectedId.value) as Domain);
const verifiedCount = computed(() => selected.value.records.filter((record) => record.status === 'verified').length);

const recordStatuses: Record<RecordStatus, { label: string; tone: Tone }> = {
    verified: { label: 'Verified', tone: 'ok' },
    pending: { label: 'Not found yet', tone: 'warn' },
    failed: { label: 'Does not match', tone: 'danger' },
};

const purposes: Record<Purpose, string> = {
    dkim: 'DKIM',
    mail_from: 'MAIL FROM',
    spf: 'SPF',
    dmarc: 'DMARC',
};

const recordColumns: TableColumn<DnsRecord>[] = [
    { accessorKey: 'purpose', header: 'Purpose' },
    { accessorKey: 'type', header: 'Type' },
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'value', header: 'Value' },
    { accessorKey: 'status', header: 'Status' },
];

const mailboxStatuses: Record<MailboxStatus, { label: string; tone: Tone }> = {
    connected: { label: 'Connected', tone: 'ok' },
    needs_reconnect: { label: 'Needs reconnect', tone: 'warn' },
    not_connected: { label: 'Not connected', tone: 'neutral' },
};

const mailboxColumns: TableColumn<Mailbox>[] = [
    { accessorKey: 'name', header: 'Rep' },
    { accessorKey: 'status', header: 'Mailbox' },
    { accessorKey: 'daily_limit', header: 'Daily limit' },
    { accessorKey: 'sent_today', header: 'Sent today' },
    { id: 'actions' },
];

const connectedCount = computed(
    () => props.microsoft.mailboxes.filter((mailbox) => mailbox.status === 'connected').length,
);

const addOpen = ref(false);
const newDomain = ref('');
</script>

<template>
    <Head title="Email sending" />

    <SettingsLayout>
        <section class="flex flex-col gap-4">
            <div class="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h2 class="font-semibold text-highlighted">Campaigns</h2>
                    <p class="text-sm text-muted">Domains campaigns can send from.</p>
                </div>
                <UButton
                    label="Add domain"
                    icon="i-lucide-plus"
                    color="neutral"
                    variant="outline"
                    @click="addOpen = true"
                />
            </div>

            <div class="grid gap-6 lg:grid-cols-[16rem_1fr]">
                <nav class="flex flex-col gap-2" aria-label="Sending domains">
                    <button
                        v-for="domain in domains"
                        :key="domain.id"
                        type="button"
                        class="rounded-md border px-4 py-3 text-left transition"
                        :class="
                            domain.id === selectedId
                                ? 'border-primary/40 bg-primary/5 ring-1 ring-primary/40'
                                : 'border-default bg-default hover:bg-elevated/50'
                        "
                        @click="selectedId = domain.id"
                    >
                        <div class="font-mono text-sm break-all text-highlighted">{{ domain.domain }}</div>
                        <div class="mt-2 flex items-center gap-2 text-xs text-muted">
                            <StatusBadge :tone="domain.status === 'verified' ? 'ok' : 'warn'">
                                {{ domain.status === 'verified' ? 'Verified' : 'Pending' }}
                            </StatusBadge>
                            <template v-if="domain.verified_at">since {{ formatDate(domain.verified_at) }}</template>
                            <template v-else>waiting for DNS records</template>
                        </div>
                    </button>
                    <p class="mt-2 text-xs text-muted">
                        Send from a subdomain such as mail.example.com to keep your main domain's reputation separate.
                    </p>
                </nav>

                <div class="flex min-w-0 flex-col gap-4">
                    <div class="flex flex-wrap items-start justify-between gap-3">
                        <div>
                            <h3 class="font-mono text-lg font-medium text-highlighted">{{ selected.domain }}</h3>
                            <p class="text-sm text-muted">
                                {{ verifiedCount }} of {{ selected.records.length }} records verified. Last checked
                                {{ formatDateTime(selected.checked_at) }}.
                            </p>
                        </div>
                        <div class="flex gap-2">
                            <UButton
                                label="Verify again"
                                icon="i-lucide-refresh-cw"
                                color="neutral"
                                variant="outline"
                            />
                            <UButton
                                label="Remove domain"
                                icon="i-lucide-trash-2"
                                color="error"
                                variant="ghost"
                                :disabled="selected.campaigns_sent > 0"
                            />
                        </div>
                    </div>

                    <UAlert
                        v-if="selected.status === 'pending'"
                        color="warning"
                        variant="subtle"
                        icon="i-lucide-clock"
                        title="Campaigns can't send from this domain yet"
                        description="Gmail and Yahoo require DKIM, SPF and DMARC for bulk senders. DNS changes can take a few hours to show up."
                    />
                    <UAlert
                        v-else
                        color="success"
                        variant="subtle"
                        icon="i-lucide-badge-check"
                        title="Ready to send"
                        description="DKIM, SPF and DMARC are in place."
                    />

                    <div class="overflow-hidden rounded-md border border-default bg-default">
                        <UTable
                            :data="selected.records"
                            :columns="recordColumns"
                            :ui="{
                                th: 'py-2 text-xs',
                                td: 'py-2.5 align-top whitespace-normal',
                                thead: 'bg-elevated/60',
                            }"
                        >
                            <template #purpose-cell="{ row }">
                                <span class="font-medium whitespace-nowrap text-highlighted">
                                    {{ purposes[row.original.purpose] }}
                                </span>
                            </template>
                            <template #type-cell="{ row }">
                                <span class="font-mono text-xs">{{ row.original.type }}</span>
                            </template>
                            <template #name-cell="{ row }">
                                <div class="flex items-start gap-1">
                                    <span class="font-mono text-xs break-all">{{ row.original.name }}</span>
                                    <CopyTextButton :value="row.original.name" label="Copy name" class="-mt-1" />
                                </div>
                            </template>
                            <template #value-cell="{ row }">
                                <div class="flex items-start gap-1">
                                    <span class="font-mono text-xs break-all">{{ row.original.value }}</span>
                                    <CopyTextButton :value="row.original.value" label="Copy value" class="-mt-1" />
                                </div>
                                <p v-if="row.original.found" class="mt-1 text-xs text-error">
                                    Found instead: <span class="font-mono">{{ row.original.found }}</span>
                                </p>
                            </template>
                            <template #status-cell="{ row }">
                                <StatusBadge :tone="recordStatuses[row.original.status].tone">
                                    {{ recordStatuses[row.original.status].label }}
                                </StatusBadge>
                            </template>
                        </UTable>
                    </div>
                </div>
            </div>
        </section>

        <section class="flex flex-col gap-4 border-t border-default pt-6">
            <div class="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h2 class="font-semibold text-highlighted">Sequences</h2>
                    <p class="text-sm text-muted">Sequence emails go out from each rep's own Microsoft 365 mailbox.</p>
                </div>
                <UButton label="Review permissions" icon="i-lucide-shield-check" color="neutral" variant="outline" />
            </div>

            <div class="grid gap-4 md:grid-cols-3">
                <UCard :ui="{ body: 'flex flex-col gap-1.5' }">
                    <div class="text-xs text-muted">Microsoft 365 tenant</div>
                    <div class="font-medium text-highlighted">{{ microsoft.tenant_name }}</div>
                    <div class="flex items-center gap-1">
                        <span class="truncate font-mono text-xs text-muted">{{ microsoft.tenant_id }}</span>
                        <CopyTextButton :value="microsoft.tenant_id" label="Copy tenant ID" />
                    </div>
                </UCard>
                <UCard :ui="{ body: 'flex flex-col gap-1.5' }">
                    <div class="text-xs text-muted">Admin consent</div>
                    <div>
                        <StatusBadge :tone="microsoft.consent.granted ? 'ok' : 'warn'">
                            {{ microsoft.consent.granted ? 'Granted' : 'Not granted' }}
                        </StatusBadge>
                    </div>
                    <div v-if="microsoft.consent.granted" class="text-xs text-muted">
                        By {{ microsoft.consent.granted_by }} on {{ formatDate(microsoft.consent.granted_at) }}
                    </div>
                </UCard>
                <UCard :ui="{ body: 'flex flex-col gap-1.5' }">
                    <div class="text-xs text-muted">Domains in this tenant</div>
                    <ul class="flex flex-wrap gap-1.5">
                        <li v-for="domain in microsoft.domains" :key="domain.domain">
                            <UBadge color="neutral" variant="outline" class="font-mono font-normal">
                                {{ domain.domain }}
                                <span v-if="domain.default" class="font-sans text-muted">default</span>
                            </UBadge>
                        </li>
                    </ul>
                </UCard>
            </div>

            <div class="overflow-hidden rounded-md border border-default bg-default">
                <div class="flex items-center justify-between border-b border-default px-4 py-2.5 text-sm">
                    <span class="font-medium text-highlighted">Rep mailboxes</span>
                    <span class="text-muted tabular-nums">
                        {{ connectedCount }} of {{ microsoft.mailboxes.length }} connected
                    </span>
                </div>
                <UTable
                    :data="microsoft.mailboxes"
                    :columns="mailboxColumns"
                    :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
                >
                    <template #name-cell="{ row }">
                        <div class="flex items-center gap-3">
                            <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                            <div>
                                <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                                <div class="font-mono text-xs text-muted">{{ row.original.email }}</div>
                            </div>
                        </div>
                    </template>
                    <template #status-cell="{ row }">
                        <StatusBadge :tone="mailboxStatuses[row.original.status].tone">
                            {{ mailboxStatuses[row.original.status].label }}
                        </StatusBadge>
                    </template>
                    <template #daily_limit-cell="{ row }">
                        <span class="tabular-nums">{{ formatNumber(row.original.daily_limit) }}</span>
                    </template>
                    <template #sent_today-cell="{ row }">
                        <div v-if="row.original.status === 'connected'" class="flex items-center gap-2">
                            <UProgress
                                :model-value="(row.original.sent_today / row.original.daily_limit) * 100"
                                size="xs"
                                class="w-20"
                            />
                            <span class="text-muted tabular-nums">{{ formatNumber(row.original.sent_today) }}</span>
                        </div>
                        <span v-else class="text-dimmed">None</span>
                    </template>
                    <template #actions-cell="{ row }">
                        <div class="flex justify-end">
                            <UButton
                                v-if="row.original.status !== 'connected'"
                                label="Send reminder"
                                icon="i-lucide-mail"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                            />
                        </div>
                    </template>
                </UTable>
            </div>
            <p class="text-sm text-muted">
                Reps connect their own mailbox from their account page. Sequence steps for a rep without a connected
                mailbox wait until they reconnect.
            </p>
        </section>
    </SettingsLayout>

    <UModal v-model:open="addOpen" title="Add sending domain">
        <template #body>
            <UFormField label="Domain" help="Waystation shows the DNS records to add once you save." required>
                <UInput v-model="newDomain" placeholder="mail.example.com" class="w-full" :ui="{ base: 'font-mono' }" />
            </UFormField>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
                <UButton label="Add domain" :disabled="!newDomain" @click="addOpen = false" />
            </div>
        </template>
    </UModal>
</template>
