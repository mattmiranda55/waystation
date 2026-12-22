<script setup lang="ts">
import type { FormError, TableColumn, TableRow } from '@nuxt/ui';
import { Head, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber, plural } from '@/lib/format';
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
    status: 'verified' | 'pending' | 'failed';
    checked_at: string | null;
    verified_at: string | null;
    broadcasts_sent: number;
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
    microsoft: null | {
        tenant_name: string;
        tenant_id: string;
        consent: { granted: boolean; granted_at: string | null; granted_by: string | null };
        domains: { domain: string; default: boolean }[];
        mailboxes: Mailbox[];
    };
}>();

const page = usePage();
const confirm = useConfirm();

const requestedId = Number(new URL(page.url, 'http://localhost').searchParams.get('domain'));
const selectedId = ref(
    props.domains.some((domain) => domain.id === requestedId) ? requestedId : props.domains.at(0)?.id,
);
const selected = computed(() => props.domains.find((domain) => domain.id === selectedId.value));
const verifiedCount = computed(() =>
    selected.value ? selected.value.records.filter((record) => record.status === 'verified').length : 0,
);

function select(domain: Domain) {
    selectedId.value = domain.id;
    router.replace({ url: `/settings/email-sending?domain=${domain.id}`, preserveState: true, preserveScroll: true });
}

const domainStatuses: Record<Domain['status'], { label: string; tone: Tone }> = {
    verified: { label: 'Verified', tone: 'ok' },
    pending: { label: 'Pending', tone: 'warn' },
    failed: { label: 'Failed', tone: 'danger' },
};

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
    { accessorKey: 'name', header: 'Name', meta: { class: { td: 'align-top whitespace-normal' } } },
    { accessorKey: 'value', header: 'Value', meta: { class: { td: 'align-top whitespace-normal' } } },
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
    { id: 'actions', header: '' },
];

const mailboxMeta = {
    class: {
        tr: (row: TableRow<Mailbox>) => (row.original.status === 'needs_reconnect' ? 'bg-warning/5' : ''),
    },
};

const connectedCount = computed(() =>
    props.microsoft ? props.microsoft.mailboxes.filter((mailbox) => mailbox.status === 'connected').length : 0,
);
const reconnectCount = computed(() =>
    props.microsoft ? props.microsoft.mailboxes.filter((mailbox) => mailbox.status === 'needs_reconnect').length : 0,
);

function usage(mailbox: Mailbox) {
    return mailbox.daily_limit === 0 ? 0 : (mailbox.sent_today / mailbox.daily_limit) * 100;
}

const checking = ref(false);

function verify(domain: Domain) {
    router.post(`/settings/sending-domains/${domain.id}/check`, undefined, {
        preserveScroll: true,
        onStart: () => (checking.value = true),
        onFinish: () => (checking.value = false),
    });
}

async function remove(domain: Domain) {
    const approved = await confirm({
        title: `Remove ${domain.domain}?`,
        description:
            'Draft and scheduled broadcasts that send from this domain need a new from address before they send.',
        confirmLabel: 'Remove domain',
    });
    if (approved) {
        router.delete(`/settings/sending-domains/${domain.id}`, {
            onSuccess: () => {
                if (!selected.value) {
                    selectedId.value = props.domains.at(0)?.id;
                }
            },
        });
    }
}

function remind(mailbox: Mailbox) {
    router.post(`/settings/users/${mailbox.id}/mailbox-reminder`, {}, { preserveScroll: true });
}

function grantConsent() {
    router.post('/settings/microsoft-consent');
}

const addOpen = ref(false);
const adding = ref(false);
const newDomain = ref({ domain: '' });

function validateDomain(state: { domain: string }): FormError[] {
    if (!/^([a-z0-9-]+\.)+[a-z]{2,}$/i.test(state.domain.trim())) {
        return [{ name: 'domain', message: 'Enter a domain such as mail.example.com.' }];
    }

    return [];
}

const domainError = ref<string>();

function addDomain() {
    router.post('/settings/sending-domains', newDomain.value, {
        onStart: () => (adding.value = true),
        onFinish: () => (adding.value = false),
        onError: (errors) => (domainError.value = errors.domain),
        onSuccess: (page) => {
            domainError.value = undefined;
            addOpen.value = false;
            newDomain.value = { domain: '' };
            selectedId.value = Number(new URL(page.url, 'http://localhost').searchParams.get('domain'));
        },
    });
}
</script>

<template>
    <Head title="Email sending" />

    <SettingsLayout>
        <div>
            <SettingsSection title="Broadcasts" stacked>
                <template #actions>
                    <UButton label="Add domain" icon="i-lucide-plus" @click="addOpen = true" />
                </template>

                <div
                    v-if="!selected"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                >
                    <UIcon name="i-lucide-globe" class="size-6 text-muted" />
                    <p class="text-sm text-muted">No sending domains yet. Add a domain to start sending broadcasts.</p>
                    <UButton label="Add domain" icon="i-lucide-plus" @click="addOpen = true" />
                </div>

                <div v-else class="grid grid-cols-1 gap-6 lg:grid-cols-[16rem_1fr]">
                    <div class="flex flex-col gap-2">
                        <div class="flex flex-col gap-2" role="group" aria-label="Sending domains">
                            <button
                                v-for="domain in domains"
                                :key="domain.id"
                                type="button"
                                class="rounded-md border px-4 py-3 text-left transition-colors focus-visible:outline-2 focus-visible:outline-primary"
                                :class="
                                    domain.id === selectedId
                                        ? 'border-primary/40 bg-primary/5 ring-1 ring-primary/40'
                                        : 'border-default bg-default hover:bg-elevated/50'
                                "
                                :aria-pressed="domain.id === selectedId"
                                @click="select(domain)"
                            >
                                <span class="block font-mono text-sm break-all text-highlighted" translate="no">
                                    {{ domain.domain }}
                                </span>
                                <span class="mt-2 flex items-center gap-2 text-xs text-muted">
                                    <StatusBadge :tone="domainStatuses[domain.status].tone">
                                        {{ domainStatuses[domain.status].label }}
                                    </StatusBadge>
                                    <template v-if="domain.verified_at">
                                        since {{ formatDate(domain.verified_at) }}
                                    </template>
                                    <template v-else>waiting for DNS records</template>
                                </span>
                            </button>
                        </div>
                    </div>

                    <div class="flex min-w-0 flex-col gap-4">
                        <div class="flex flex-wrap items-start justify-between gap-3">
                            <div class="min-w-0">
                                <h3 class="font-mono text-base font-medium break-all text-highlighted" translate="no">
                                    {{ selected.domain }}
                                </h3>
                                <p class="text-sm text-muted">
                                    {{ verifiedCount }} of {{ plural(selected.records.length, 'record') }} verified.
                                    <template v-if="selected.checked_at">
                                        Last checked {{ formatDateTime(selected.checked_at) }}.
                                    </template>
                                </p>
                            </div>
                            <div class="flex gap-2">
                                <UButton
                                    label="Verify again"
                                    icon="i-lucide-refresh-cw"
                                    color="neutral"
                                    variant="outline"
                                    :loading="checking"
                                    @click="verify(selected)"
                                />
                                <UTooltip
                                    v-if="selected.broadcasts_sent > 0"
                                    text="Domains that have sent broadcasts can't be removed."
                                >
                                    <span tabindex="0" class="inline-flex rounded-md">
                                        <UButton
                                            label="Remove domain"
                                            icon="i-lucide-trash-2"
                                            color="error"
                                            variant="ghost"
                                            disabled
                                        />
                                    </span>
                                </UTooltip>
                                <UButton
                                    v-else
                                    label="Remove domain"
                                    icon="i-lucide-trash-2"
                                    color="error"
                                    variant="ghost"
                                    @click="remove(selected)"
                                />
                            </div>
                        </div>

                        <UAlert
                            v-if="selected.status === 'failed'"
                            color="error"
                            variant="subtle"
                            icon="i-lucide-circle-x"
                            title="Amazon SES couldn't verify this domain"
                            description="Check that the DKIM and MAIL FROM records match exactly, then verify again."
                        />
                        <UAlert
                            v-else-if="selected.status === 'pending'"
                            color="warning"
                            variant="subtle"
                            icon="i-lucide-clock"
                            title="Broadcasts can't send from this domain yet"
                            description="Gmail and Yahoo require DKIM, SPF and DMARC for bulk senders. DNS changes can take a few hours to show up."
                        />
                        <UAlert
                            v-else
                            color="success"
                            variant="subtle"
                            icon="i-lucide-badge-check"
                            title="Ready to send"
                        />

                        <div class="overflow-hidden rounded-md border border-default bg-default">
                            <UTable :data="selected.records" :columns="recordColumns" :ui="{ td: 'py-2.5' }">
                                <template #purpose-cell="{ row }">
                                    <span class="font-medium whitespace-nowrap text-highlighted">
                                        {{ purposes[row.original.purpose] }}
                                    </span>
                                </template>
                                <template #type-cell="{ row }">
                                    <span class="font-mono text-xs" translate="no">{{ row.original.type }}</span>
                                </template>
                                <template #name-cell="{ row }">
                                    <div class="flex items-start gap-1">
                                        <span class="font-mono text-xs break-all" translate="no">
                                            {{ row.original.name }}
                                        </span>
                                        <CopyTextButton :value="row.original.name" label="Copy name" class="-mt-1" />
                                    </div>
                                </template>
                                <template #value-cell="{ row }">
                                    <div class="flex items-start gap-1">
                                        <span class="font-mono text-xs break-all" translate="no">
                                            {{ row.original.value }}
                                        </span>
                                        <CopyTextButton :value="row.original.value" label="Copy value" class="-mt-1" />
                                    </div>
                                    <p v-if="row.original.found" class="mt-1 text-xs text-error">
                                        Found instead:
                                        <span class="font-mono break-all" translate="no">{{ row.original.found }}</span>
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
            </SettingsSection>

            <SettingsSection v-if="microsoft" title="Sequences" stacked>
                <template #actions>
                    <UButton
                        label="Review permissions"
                        icon="i-lucide-shield-check"
                        color="neutral"
                        variant="outline"
                        @click="grantConsent"
                    />
                </template>

                <div class="flex flex-col gap-4">
                    <UAlert
                        v-if="!microsoft.consent.granted"
                        color="warning"
                        variant="subtle"
                        icon="i-lucide-shield-alert"
                        title="Sequences can't send until an admin grants consent"
                        description="A Microsoft 365 admin needs to approve Waystation's mail permissions for this tenant."
                        :actions="[
                            { label: 'Grant consent', color: 'warning', variant: 'solid', onClick: grantConsent },
                        ]"
                    />

                    <dl
                        class="grid divide-y divide-default rounded-md border border-default bg-default md:grid-cols-3 md:divide-x md:divide-y-0"
                    >
                        <div class="flex flex-col gap-1.5 px-4 py-3">
                            <dt class="text-xs text-muted">Admin consent</dt>
                            <dd>
                                <StatusBadge :tone="microsoft.consent.granted ? 'ok' : 'warn'">
                                    {{ microsoft.consent.granted ? 'Granted' : 'Not granted' }}
                                </StatusBadge>
                            </dd>
                            <dd v-if="microsoft.consent.granted_at" class="text-xs text-muted">
                                By {{ microsoft.consent.granted_by }} on {{ formatDate(microsoft.consent.granted_at) }}
                            </dd>
                        </div>
                        <div class="flex min-w-0 flex-col gap-1.5 px-4 py-3">
                            <dt class="text-xs text-muted">Microsoft 365 tenant</dt>
                            <dd v-if="microsoft.tenant_name" class="text-sm font-medium text-highlighted">
                                {{ microsoft.tenant_name }}
                            </dd>
                            <dd class="flex min-w-0 items-center gap-1">
                                <span class="truncate font-mono text-xs text-muted" translate="no">
                                    {{ microsoft.tenant_id }}
                                </span>
                                <CopyTextButton :value="microsoft.tenant_id" label="Copy tenant ID" />
                            </dd>
                        </div>
                        <div class="flex flex-col gap-1.5 px-4 py-3">
                            <dt class="text-xs text-muted">Domains in this tenant</dt>
                            <dd>
                                <span v-if="!microsoft.domains.length" class="text-sm text-muted">
                                    Shown after consent
                                </span>
                                <ul v-else class="flex flex-wrap gap-1.5">
                                    <li v-for="domain in microsoft.domains" :key="domain.domain">
                                        <UBadge color="neutral" variant="outline" class="font-mono font-normal">
                                            <span translate="no">{{ domain.domain }}</span>
                                            <span v-if="domain.default" class="font-sans text-muted">default</span>
                                        </UBadge>
                                    </li>
                                </ul>
                            </dd>
                        </div>
                    </dl>

                    <div class="overflow-hidden rounded-md border border-default bg-default">
                        <div
                            class="flex flex-wrap items-center justify-between gap-2 border-b border-default px-4 py-2.5 text-sm"
                        >
                            <h3 class="font-medium text-highlighted">Rep mailboxes</h3>
                            <div class="flex items-center gap-3 text-muted tabular-nums">
                                <span v-if="reconnectCount" class="inline-flex items-center gap-1 text-warning">
                                    <UIcon name="i-lucide-triangle-alert" class="size-4" />
                                    {{ plural(reconnectCount, 'mailbox', 'mailboxes') }} need reconnecting
                                </span>
                                <span>{{ connectedCount }} of {{ microsoft.mailboxes.length }} connected</span>
                            </div>
                        </div>
                        <UTable :data="microsoft.mailboxes" :columns="mailboxColumns" :meta="mailboxMeta">
                            <template #name-cell="{ row }">
                                <div class="flex items-center gap-3">
                                    <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                                    <div class="min-w-0">
                                        <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                                        <div class="truncate font-mono text-xs text-muted" translate="no">
                                            {{ row.original.email }}
                                        </div>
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
                                        :model-value="usage(row.original)"
                                        :color="usage(row.original) >= 90 ? 'warning' : 'primary'"
                                        size="xs"
                                        class="w-20"
                                        :aria-label="`${row.original.sent_today} of ${row.original.daily_limit} sent today`"
                                    />
                                    <span class="text-muted tabular-nums">
                                        {{ formatNumber(row.original.sent_today) }}
                                    </span>
                                </div>
                                <span v-else class="text-muted">None</span>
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
                                        :aria-label="`Send reminder to ${row.original.name}`"
                                        @click="remind(row.original)"
                                    />
                                </div>
                            </template>
                            <template #empty>
                                <p class="text-sm text-muted">No reps yet. Invite users from the Users tab.</p>
                            </template>
                        </UTable>
                    </div>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal v-model:open="addOpen" title="Add sending domain" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm id="domain-form" :state="newDomain" :validate="validateDomain" @submit="addDomain">
                <UFormField label="Domain" name="domain" required :error="domainError">
                    <UInput
                        v-model="newDomain.domain"
                        placeholder="mail.example.com"
                        class="w-full"
                        :ui="{ base: 'font-mono' }"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
            <UButton type="submit" form="domain-form" label="Add domain" :loading="adding" />
        </template>
    </UModal>
</template>
