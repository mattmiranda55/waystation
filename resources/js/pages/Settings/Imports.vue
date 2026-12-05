<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber } from '@/lib/format';
import type { Tone } from '@/types';

type Source = 'hubspot' | 'sendy' | 'csv';
type Status = 'running' | 'completed' | 'completed_with_skips' | 'failed';

interface Import {
    id: number;
    source: Source;
    name: string;
    status: Status;
    progress: number;
    started_by: { id: number; name: string };
    started_at: string;
    finished_at: string | null;
    counts: { created: number; updated: number; skipped: number; suppressed: number };
    error?: string;
}

defineProps<{ imports: Import[] }>();

const sources: Record<
    Source,
    { label: string; icon: string; description: string; imports: string[]; skips: string[]; action: string }
> = {
    hubspot: {
        label: 'HubSpot',
        icon: 'i-lucide-cloud-download',
        description: 'Contacts, companies, notes and lists, using a private app token.',
        imports: [
            'Contacts and companies',
            'Custom properties',
            'Notes',
            'Owners, matched to users by email',
            'Static lists',
        ],
        skips: [
            'Deals, dynamic lists and email engagement history',
            'Contacts without an email, which are listed in the report',
        ],
        action: 'Import from HubSpot',
    },
    sendy: {
        label: 'Sendy',
        icon: 'i-lucide-mail',
        description: 'Lists, subscribers, templates and suppressions, read from its database.',
        imports: [
            'Each list becomes a static list',
            'Subscribers',
            'Templates',
            'Unsubscribes, bounces and complaints, added to the suppression list',
        ],
        skips: ['Campaign history', 'Subscription types, which you create in Waystation'],
        action: 'Import from Sendy',
    },
    csv: {
        label: 'CSV file',
        icon: 'i-lucide-file-spreadsheet',
        description: 'Contacts from any system. You map each column before anything is saved.',
        imports: [
            'Contacts, matched by email',
            'Companies, matched by domain',
            'Tags, lifecycle stage and custom fields',
        ],
        skips: ['Rows without an email, which are listed in the report'],
        action: 'Upload CSV',
    },
};

const statuses: Record<Status, { label: string; tone: Tone }> = {
    running: { label: 'Running', tone: 'info' },
    completed: { label: 'Completed', tone: 'ok' },
    completed_with_skips: { label: 'Completed with skips', tone: 'warn' },
    failed: { label: 'Failed', tone: 'danger' },
};

const columns: TableColumn<Import>[] = [
    { accessorKey: 'name', header: 'Import' },
    { accessorKey: 'status', header: 'Status' },
    { id: 'created', header: 'Created' },
    { id: 'updated', header: 'Updated' },
    { id: 'skipped', header: 'Skipped' },
    { id: 'suppressed', header: 'Suppressed' },
    { id: 'started', header: 'Started' },
    { id: 'actions' },
];

const open = ref<Source | null>(null);

const hubspotToken = ref('');
const hubspotParts = ref(['contacts', 'companies', 'properties', 'notes', 'owners', 'lists']);
const hubspotOptions = [
    { value: 'contacts', label: 'Contacts' },
    { value: 'companies', label: 'Companies' },
    { value: 'properties', label: 'Custom properties' },
    { value: 'notes', label: 'Notes' },
    { value: 'owners', label: 'Owners' },
    { value: 'lists', label: 'Static lists' },
];

const sendy = ref({ host: '', port: '3306', database: 'sendy', username: '', password: '' });

const csvFile = ref<File | null>(null);
const fieldOptions = [
    { value: 'email', label: 'Email' },
    { value: 'first_name', label: 'First name' },
    { value: 'last_name', label: 'Last name' },
    { value: 'company', label: 'Company name' },
    { value: 'lifecycle_stage', label: 'Lifecycle stage' },
    { value: 'tags', label: 'Tags' },
    { value: 'custom.industry', label: 'Custom field: Industry' },
    { value: 'skip', label: 'Do not import' },
];
const mapping = ref([
    { column: 'Email Address', sample: 'j.alvarez@northwind.io', field: 'email' },
    { column: 'First Name', sample: 'Javier', field: 'first_name' },
    { column: 'Last Name', sample: 'Alvarez', field: 'last_name' },
    { column: 'Company', sample: 'Northwind', field: 'company' },
    { column: 'Industry', sample: 'Logistics', field: 'custom.industry' },
    { column: 'Badge Scanned', sample: 'Yes', field: 'skip' },
]);
const updateExisting = ref(true);
const addToList = ref('');
</script>

<template>
    <Head title="Imports" />

    <SettingsLayout>
        <div>
            <SettingsSection
                title="Start an import"
                description="Contacts are matched on email, so running an import again updates them."
            >
                <ul class="divide-y divide-default rounded-md border border-default bg-default">
                    <li v-for="(source, key) in sources" :key="key" class="flex flex-wrap items-center gap-4 px-4 py-3">
                        <span class="grid size-9 shrink-0 place-items-center rounded-md bg-primary/10 text-primary">
                            <UIcon :name="source.icon" class="size-5" />
                        </span>
                        <div class="min-w-0 flex-1">
                            <div class="font-medium text-highlighted">{{ source.label }}</div>
                            <p class="text-sm text-muted">{{ source.description }}</p>
                        </div>
                        <UPopover mode="hover" :content="{ align: 'end' }">
                            <UButton label="What's imported" color="neutral" variant="link" size="sm" />
                            <template #content>
                                <div class="flex w-80 flex-col gap-3 p-4 text-sm">
                                    <ul class="flex flex-col gap-1.5">
                                        <li v-for="item in source.imports" :key="item" class="flex gap-2">
                                            <UIcon name="i-lucide-check" class="mt-0.5 size-4 shrink-0 text-success" />
                                            {{ item }}
                                        </li>
                                    </ul>
                                    <div class="border-t border-default pt-3">
                                        <h3 class="text-xs font-medium text-muted">Not imported</h3>
                                        <ul class="mt-1.5 flex flex-col gap-1.5 text-muted">
                                            <li v-for="item in source.skips" :key="item" class="flex gap-2">
                                                <UIcon name="i-lucide-minus" class="mt-0.5 size-4 shrink-0" />
                                                {{ item }}
                                            </li>
                                        </ul>
                                    </div>
                                </div>
                            </template>
                        </UPopover>
                        <UButton :label="source.action" color="neutral" variant="outline" @click="open = key" />
                    </li>
                </ul>
            </SettingsSection>
        </div>

        <section class="flex flex-col gap-3">
            <h2 class="font-semibold text-highlighted">History</h2>
            <div class="overflow-hidden rounded-md border border-default bg-default">
                <UTable
                    :data="imports"
                    :columns="columns"
                    :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
                >
                    <template #name-cell="{ row }">
                        <div class="flex items-center gap-3">
                            <UIcon :name="sources[row.original.source].icon" class="size-4 text-muted" />
                            <div>
                                <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                                <div class="text-xs text-muted">{{ sources[row.original.source].label }}</div>
                            </div>
                        </div>
                    </template>
                    <template #status-cell="{ row }">
                        <div class="flex flex-col gap-1.5">
                            <StatusBadge :tone="statuses[row.original.status].tone" class="self-start">
                                {{ statuses[row.original.status].label }}
                            </StatusBadge>
                            <UProgress
                                v-if="row.original.status === 'running'"
                                :model-value="row.original.progress * 100"
                                size="xs"
                                class="w-32"
                            />
                            <span
                                v-if="row.original.error"
                                class="max-w-64 truncate text-xs text-error"
                                :title="row.original.error"
                            >
                                {{ row.original.error }}
                            </span>
                        </div>
                    </template>
                    <template #created-cell="{ row }">
                        <span class="tabular-nums">{{ formatNumber(row.original.counts.created) }}</span>
                    </template>
                    <template #updated-cell="{ row }">
                        <span class="tabular-nums">{{ formatNumber(row.original.counts.updated) }}</span>
                    </template>
                    <template #skipped-cell="{ row }">
                        <span
                            class="tabular-nums"
                            :class="row.original.counts.skipped ? 'text-warning' : 'text-dimmed'"
                        >
                            {{ formatNumber(row.original.counts.skipped) }}
                        </span>
                    </template>
                    <template #suppressed-cell="{ row }">
                        <span class="tabular-nums" :class="!row.original.counts.suppressed && 'text-dimmed'">
                            {{ formatNumber(row.original.counts.suppressed) }}
                        </span>
                    </template>
                    <template #started-cell="{ row }">
                        <div class="text-muted tabular-nums">{{ formatDateTime(row.original.started_at) }}</div>
                        <div class="text-xs text-dimmed">{{ row.original.started_by.name }}</div>
                    </template>
                    <template #actions-cell="{ row }">
                        <div class="flex justify-end">
                            <UButton
                                v-if="row.original.status !== 'running'"
                                label="View report"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                trailing-icon="i-lucide-chevron-right"
                            />
                            <UButton v-else label="Cancel" color="neutral" variant="ghost" size="sm" />
                        </div>
                    </template>
                </UTable>
            </div>
        </section>
    </SettingsLayout>

    <UModal
        :open="open === 'hubspot'"
        title="Import from HubSpot"
        description="Create a private app in HubSpot with read access to CRM objects, lists and owners."
        @update:open="open = null"
    >
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Private app access token" required>
                    <UInput v-model="hubspotToken" type="password" placeholder="pat-na1-..." class="w-full" />
                </UFormField>
                <UFormField label="What to import">
                    <UCheckboxGroup v-model="hubspotParts" :items="hubspotOptions" class="grid grid-cols-2 gap-2" />
                </UFormField>
                <p class="text-xs text-muted">
                    You can leave this page while the import runs. The report lists every skipped record.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
                <UButton label="Start import" :disabled="!hubspotToken" @click="open = null" />
            </div>
        </template>
    </UModal>

    <UModal
        :open="open === 'sendy'"
        title="Import from Sendy"
        description="A read-only database user is enough."
        @update:open="open = null"
    >
        <template #body>
            <div class="grid grid-cols-3 gap-4">
                <UFormField label="Host" class="col-span-2" required>
                    <UInput v-model="sendy.host" placeholder="db.internal.example.com" class="w-full" />
                </UFormField>
                <UFormField label="Port">
                    <UInput v-model="sendy.port" class="w-full" />
                </UFormField>
                <UFormField label="Database" class="col-span-3" required>
                    <UInput v-model="sendy.database" class="w-full" />
                </UFormField>
                <UFormField label="Username" class="col-span-3 sm:col-span-1" required>
                    <UInput v-model="sendy.username" class="w-full" />
                </UFormField>
                <UFormField label="Password" class="col-span-3 sm:col-span-2" required>
                    <UInput v-model="sendy.password" type="password" class="w-full" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-between gap-2">
                <UButton label="Test connection" color="neutral" variant="outline" icon="i-lucide-plug" />
                <div class="flex gap-2">
                    <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
                    <UButton label="Start import" @click="open = null" />
                </div>
            </div>
        </template>
    </UModal>

    <UModal :open="open === 'csv'" title="Upload CSV" :ui="{ content: 'sm:max-w-2xl' }" @update:open="open = null">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFileUpload
                    v-model="csvFile"
                    accept=".csv"
                    label="Drop a CSV file here"
                    description="The first row must hold column names."
                    class="min-h-32 w-full"
                />
                <div>
                    <h3 class="text-sm font-medium text-highlighted">Map columns</h3>
                    <p class="text-xs text-muted">
                        Preview from trade-show-leads-dec.csv. One column must map to Email.
                    </p>
                    <div class="mt-3 divide-y divide-default rounded-md border border-default">
                        <div
                            v-for="row in mapping"
                            :key="row.column"
                            class="grid grid-cols-[1fr_1fr_14rem] items-center gap-3 px-3 py-2 text-sm"
                        >
                            <span class="font-medium text-highlighted">{{ row.column }}</span>
                            <span class="truncate font-mono text-xs text-muted">{{ row.sample }}</span>
                            <USelect v-model="row.field" :items="fieldOptions" size="sm" class="w-full" />
                        </div>
                    </div>
                </div>
                <div class="flex flex-col gap-3">
                    <UCheckbox
                        v-model="updateExisting"
                        label="Update contacts that already exist"
                        description="Empty cells never clear a field that has a value."
                    />
                    <UFormField label="Add every imported contact to a static list" hint="Optional">
                        <UInput v-model="addToList" placeholder="List name" class="w-full" />
                    </UFormField>
                </div>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
                <UButton label="Start import" @click="open = null" />
            </div>
        </template>
    </UModal>
</template>
