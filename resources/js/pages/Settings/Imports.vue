<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, formatPercent } from '@/lib/format';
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

const props = defineProps<{ imports: Import[]; lists: string[] }>();

const confirm = useConfirm();
const toast = useToast();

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
const starting = ref(false);

function start() {
    const label = open.value ? sources[open.value].label : '';
    starting.value = true;
    setTimeout(() => {
        starting.value = false;
        open.value = null;
        toast.add({
            title: `${label} import started`,
            description: 'It shows in the history below while it runs.',
            color: 'success',
            icon: 'i-lucide-check',
        });
    }, 400);
}

async function cancelImport(item: Import) {
    const approved = await confirm({
        title: `Cancel ${item.name}?`,
        description: `Records saved so far stay. The rest of the ${sources[item.source].label} import is skipped.`,
        confirmLabel: 'Cancel import',
    });
    if (approved) {
        toast.add({ title: 'Import canceled', color: 'success', icon: 'i-lucide-check' });
    }
}

const hubspot = ref({ token: '', parts: ['contacts', 'companies', 'properties', 'notes', 'owners', 'lists'] });
const hubspotOptions = [
    { value: 'contacts', label: 'Contacts' },
    { value: 'companies', label: 'Companies' },
    { value: 'properties', label: 'Custom properties' },
    { value: 'notes', label: 'Notes' },
    { value: 'owners', label: 'Owners' },
    { value: 'lists', label: 'Static lists' },
];

function validateHubspot(state: typeof hubspot.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.token.trim()) {
        errors.push({ name: 'token', message: 'Paste the access token from your HubSpot private app.' });
    }
    if (!state.parts.length) {
        errors.push({ name: 'parts', message: 'Pick at least one thing to import.' });
    }

    return errors;
}

const sendy = ref({ host: '', port: 3306, database: 'sendy', username: '', password: '' });
const testing = ref(false);

function validateSendy(state: typeof sendy.value): FormError[] {
    const required = {
        host: 'Enter the database host.',
        database: 'Enter the database name.',
        username: 'Enter a username.',
        password: 'Enter the password.',
    };

    return Object.entries(required)
        .filter(([field]) => !String(state[field as keyof typeof required]).trim())
        .map(([name, message]) => ({ name, message }));
}

function testConnection() {
    testing.value = true;
    setTimeout(() => {
        testing.value = false;
        toast.add({ title: `Connected to ${sendy.value.database}`, color: 'success', icon: 'i-lucide-plug' });
    }, 600);
}

const csv = ref({ file: null as File | null, updateExisting: true, list: '' });
const listOptions = ref([...props.lists]);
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

function createList(name: string) {
    listOptions.value.push(name);
    csv.value.list = name;
}

function validateCsv(state: typeof csv.value): FormError[] {
    if (!state.file) {
        return [{ name: 'file', message: 'Choose a CSV file.' }];
    }
    if (!mapping.value.some((row) => row.field === 'email')) {
        return [{ name: 'mapping', message: 'Map one column to Email.' }];
    }

    return [];
}
</script>

<template>
    <Head title="Imports" />

    <SettingsLayout>
        <div>
            <SettingsSection
                title="Start an import"
                description="Contacts are matched on email, so running an import again updates them."
                stacked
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
                        <UPopover :content="{ align: 'end' }">
                            <UButton
                                label="What's imported"
                                color="neutral"
                                variant="link"
                                size="sm"
                                :aria-label="`What's imported from ${source.label}`"
                            />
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

            <SettingsSection title="History" stacked>
                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="imports" :columns="columns">
                        <template #name-cell="{ row }">
                            <div class="flex items-center gap-3">
                                <UIcon :name="sources[row.original.source].icon" class="size-4 text-muted" />
                                <div>
                                    <div class="font-medium text-highlighted" translate="no">
                                        {{ row.original.name }}
                                    </div>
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
                                    :aria-label="`${formatPercent(row.original.progress)} imported`"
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
                                :class="row.original.counts.skipped ? 'text-warning' : 'text-muted'"
                            >
                                {{ formatNumber(row.original.counts.skipped) }}
                            </span>
                        </template>
                        <template #suppressed-cell="{ row }">
                            <span class="tabular-nums" :class="!row.original.counts.suppressed && 'text-muted'">
                                {{ formatNumber(row.original.counts.suppressed) }}
                            </span>
                        </template>
                        <template #started-cell="{ row }">
                            <div class="text-muted tabular-nums">{{ formatDateTime(row.original.started_at) }}</div>
                            <div class="text-xs text-muted">{{ row.original.started_by.name }}</div>
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end">
                                <UButton
                                    v-if="row.original.status === 'running'"
                                    label="Cancel import"
                                    color="error"
                                    variant="soft"
                                    size="sm"
                                    @click="cancelImport(row.original)"
                                />
                                <UButton
                                    v-else
                                    label="View report"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    trailing-icon="i-lucide-chevron-right"
                                    :to="`/settings/imports/${row.original.id}`"
                                    :aria-label="`View report for ${row.original.name}`"
                                />
                            </div>
                        </template>
                        <template #empty>
                            <p class="text-sm text-muted">No imports yet. Pick a source above to bring in contacts.</p>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        :open="open === 'hubspot'"
        title="Import from HubSpot"
        description="Create a private app in HubSpot with read access to CRM objects, lists and owners."
        :ui="{ footer: 'justify-end' }"
        @update:open="open = null"
    >
        <template #body>
            <UForm
                id="hubspot-form"
                :state="hubspot"
                :validate="validateHubspot"
                class="flex flex-col gap-5"
                @submit="start"
            >
                <UFormField label="Private app access token" name="token" required>
                    <UInput
                        v-model="hubspot.token"
                        type="password"
                        placeholder="pat-na1-…"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                        :ui="{ base: 'font-mono' }"
                    />
                </UFormField>
                <UFormField label="What to import" name="parts">
                    <UCheckboxGroup
                        v-model="hubspot.parts"
                        :items="hubspotOptions"
                        :ui="{ fieldset: 'grid grid-cols-2 gap-2' }"
                    />
                </UFormField>
                <p class="text-xs text-muted">
                    You can leave this page while the import runs. The report lists every skipped record.
                </p>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
            <UButton type="submit" form="hubspot-form" label="Start import" :loading="starting" />
        </template>
    </UModal>

    <UModal
        :open="open === 'sendy'"
        title="Import from Sendy"
        description="A read-only database user is enough."
        :ui="{ footer: 'justify-between' }"
        @update:open="open = null"
    >
        <template #body>
            <UForm
                id="sendy-form"
                :state="sendy"
                :validate="validateSendy"
                class="grid grid-cols-3 gap-4"
                @submit="start"
            >
                <UFormField label="Host" name="host" class="col-span-3 sm:col-span-2" required>
                    <UInput
                        v-model="sendy.host"
                        placeholder="db.internal.example.com"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                    />
                </UFormField>
                <UFormField label="Port" name="port" class="col-span-3 sm:col-span-1">
                    <UInputNumber
                        v-model="sendy.port"
                        :min="1"
                        :max="65535"
                        :format-options="{ useGrouping: false }"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Database" name="database" class="col-span-3" required>
                    <UInput v-model="sendy.database" class="w-full" autocomplete="off" spellcheck="false" />
                </UFormField>
                <UFormField label="Username" name="username" class="col-span-3 sm:col-span-1" required>
                    <UInput v-model="sendy.username" class="w-full" autocomplete="off" spellcheck="false" />
                </UFormField>
                <UFormField label="Password" name="password" class="col-span-3 sm:col-span-2" required>
                    <UInput v-model="sendy.password" type="password" class="w-full" autocomplete="new-password" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton
                label="Test connection"
                color="neutral"
                variant="outline"
                icon="i-lucide-plug"
                :loading="testing"
                @click="testConnection"
            />
            <div class="flex gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
                <UButton type="submit" form="sendy-form" label="Start import" :loading="starting" />
            </div>
        </template>
    </UModal>

    <UModal
        :open="open === 'csv'"
        title="Upload CSV"
        :ui="{ content: 'sm:max-w-2xl', footer: 'justify-end' }"
        @update:open="open = null"
    >
        <template #body>
            <UForm id="csv-form" :state="csv" :validate="validateCsv" class="flex flex-col gap-5" @submit="start">
                <UFormField name="file">
                    <UFileUpload
                        v-model="csv.file"
                        accept=".csv"
                        label="Drop a CSV file here"
                        description="The first row must hold column names."
                        class="min-h-32 w-full"
                    />
                </UFormField>

                <UFormField name="mapping">
                    <h3 class="text-sm font-medium text-highlighted">Map columns</h3>
                    <template v-if="csv.file">
                        <p class="text-xs text-muted">
                            Preview from <span translate="no">{{ csv.file.name }}</span>. One column must map to Email.
                        </p>
                        <div class="mt-3 divide-y divide-default rounded-md border border-default">
                            <div
                                v-for="row in mapping"
                                :key="row.column"
                                class="grid grid-cols-1 gap-1.5 px-3 py-2 text-sm sm:grid-cols-[1fr_1fr_14rem] sm:items-center sm:gap-3"
                            >
                                <span class="font-medium text-highlighted" translate="no">{{ row.column }}</span>
                                <span class="truncate font-mono text-xs text-muted" translate="no">
                                    {{ row.sample }}
                                </span>
                                <USelect
                                    v-model="row.field"
                                    :items="fieldOptions"
                                    size="sm"
                                    class="w-full"
                                    :aria-label="`Field for ${row.column}`"
                                />
                            </div>
                        </div>
                    </template>
                    <p
                        v-else
                        class="mt-2 rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
                    >
                        Choose a file to see its columns here.
                    </p>
                </UFormField>

                <div class="flex flex-col gap-3">
                    <UCheckbox
                        v-model="csv.updateExisting"
                        label="Update contacts that already exist"
                        description="Empty cells never clear a field that has a value."
                    />
                    <UFormField label="Add every imported contact to a static list" name="list" hint="Optional">
                        <UInputMenu
                            v-model="csv.list"
                            :items="listOptions"
                            create-item
                            placeholder="Pick a list or type a new name"
                            class="w-full"
                            @create="createList"
                        />
                    </UFormField>
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="open = null" />
            <UButton type="submit" form="csv-form" label="Start import" :loading="starting" />
        </template>
    </UModal>
</template>
