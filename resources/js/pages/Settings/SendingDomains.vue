<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatDateTime } from '@/lib/format';
import type { Tone } from '@/types';

type Status = 'verified' | 'pending' | 'failed';
type Purpose = 'dkim' | 'mail_from' | 'spf' | 'dmarc';

interface DnsRecord {
    purpose: Purpose;
    type: 'CNAME' | 'MX' | 'TXT';
    name: string;
    value: string;
    status: Status;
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

const props = defineProps<{ region: string; domains: Domain[] }>();

const selectedId = ref(props.domains[0].id);
const selected = computed(() => props.domains.find((domain) => domain.id === selectedId.value) as Domain);
const verifiedCount = computed(() => selected.value.records.filter((record) => record.status === 'verified').length);

const statuses: Record<Status, { label: string; tone: Tone }> = {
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

const columns: TableColumn<DnsRecord>[] = [
    { accessorKey: 'purpose', header: 'Purpose' },
    { accessorKey: 'type', header: 'Type' },
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'value', header: 'Value' },
    { accessorKey: 'status', header: 'Status' },
];

const addOpen = ref(false);
const newDomain = ref('');
</script>

<template>
    <Head title="Sending domains" />

    <PageHeader
        title="Sending domains"
        :description="`Campaigns send through Amazon SES in ${region}. Add the DNS records below so mailbox providers trust your mail.`"
    >
        <template #actions>
            <UButton label="Add domain" icon="i-lucide-plus" @click="addOpen = true" />
        </template>
    </PageHeader>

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
                Use a subdomain such as mail.example.com so campaign sending does not affect your main domain's
                reputation.
            </p>
        </nav>

        <section class="flex min-w-0 flex-col gap-4">
            <div class="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 class="font-mono text-lg font-medium text-highlighted">{{ selected.domain }}</h2>
                    <p class="text-sm text-muted">
                        {{ verifiedCount }} of {{ selected.records.length }} records verified. Last checked
                        {{ formatDateTime(selected.checked_at) }}.
                    </p>
                </div>
                <div class="flex gap-2">
                    <UButton label="Verify again" icon="i-lucide-refresh-cw" color="neutral" variant="outline" />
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
                title="Campaigns cannot send from this domain yet"
                description="Gmail and Yahoo require DKIM, SPF and DMARC for bulk senders. DNS changes can take a few hours to show up."
            />
            <UAlert
                v-else
                color="success"
                variant="subtle"
                icon="i-lucide-badge-check"
                title="Ready to send"
                description="DKIM, SPF and DMARC are in place, which Gmail and Yahoo require for bulk senders."
            />

            <div class="overflow-hidden rounded-md border border-default bg-default">
                <UTable
                    :data="selected.records"
                    :columns="columns"
                    :ui="{ th: 'py-2 text-xs', td: 'py-2.5 align-top whitespace-normal', thead: 'bg-elevated/60' }"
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
                        <StatusBadge :tone="statuses[row.original.status].tone">
                            {{ statuses[row.original.status].label }}
                        </StatusBadge>
                    </template>
                </UTable>
            </div>

            <dl class="grid gap-4 text-sm sm:grid-cols-3">
                <div>
                    <dt class="font-medium text-highlighted">DKIM</dt>
                    <dd class="mt-1 text-muted">Three CNAME records let SES sign your mail with Easy DKIM.</dd>
                </div>
                <div>
                    <dt class="font-medium text-highlighted">MAIL FROM and SPF</dt>
                    <dd class="mt-1 text-muted">
                        Bounces return to a bounce subdomain you own, so SPF passes on your domain instead of SES's.
                    </dd>
                </div>
                <div>
                    <dt class="font-medium text-highlighted">DMARC</dt>
                    <dd class="mt-1 text-muted">Tells providers what to do with mail that fails DKIM and SPF.</dd>
                </div>
            </dl>
        </section>
    </div>

    <UModal v-model:open="addOpen" title="Add sending domain">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField
                    label="Domain"
                    help="Use a subdomain you send campaigns from, for example mail.example.com."
                    required
                >
                    <UInput
                        v-model="newDomain"
                        placeholder="mail.example.com"
                        class="w-full"
                        :ui="{ base: 'font-mono' }"
                    />
                </UFormField>
                <p class="text-xs text-muted">
                    Waystation registers the domain with SES and shows the DNS records to add. All domains use the same
                    SES account and region.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
                <UButton label="Add domain" :disabled="!newDomain" @click="addOpen = false" />
            </div>
        </template>
    </UModal>
</template>
