<script setup lang="ts">
import type { FormDataConvertible } from '@inertiajs/core';
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, onUnmounted, ref, watch } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { readPreview } from '@/lib/csv';
import { formatDateTime, formatNumber, formatPercent } from '@/lib/format';
import type { Tone } from '@/types';

type Source = 'hubspot' | 'sendy' | 'csv';
type Status = 'running' | 'stalled' | 'completed' | 'completed_with_skips' | 'failed' | 'canceled';

interface Import {
    id: number;
    source: Source;
    name: string;
    status: Status;
    progress: number;
    started_by: { id: number; name: string } | null;
    started_at: string;
    finished_at: string | null;
    counts: { created: number; updated: number; skipped: number; suppressed: number };
    error: string | null;
}

const props = defineProps<{
    imports: Import[];
    lists: { id: number; name: string }[];
    fields: { value: string; label: string }[];
}>();

const confirm = useConfirm();

const sources: Record<Source, { label: string; icon: string }> = {
    csv: { label: 'CSV file', icon: 'i-lucide-file-spreadsheet' },
    hubspot: { label: 'HubSpot', icon: 'i-lucide-cloud-download' },
    sendy: { label: 'Sendy', icon: 'i-lucide-mail' },
};

const sourceItems = (Object.keys(sources) as Source[]).map((value) => ({ value, ...sources[value] }));

const statuses: Record<Status, { label: string; tone: Tone }> = {
    running: { label: 'Running', tone: 'info' },
    stalled: { label: 'Waiting for recovery', tone: 'warn' },
    completed: { label: 'Completed', tone: 'ok' },
    completed_with_skips: { label: 'Completed with skips', tone: 'warn' },
    failed: { label: 'Failed', tone: 'danger' },
    canceled: { label: 'Canceled', tone: 'neutral' },
};

const running = computed(() => props.imports.some((item) => ['running', 'stalled'].includes(item.status)));
let poll: ReturnType<typeof setInterval> | undefined;

watch(
    running,
    (value) => {
        clearInterval(poll);
        if (value) {
            poll = setInterval(() => router.reload({ only: ['imports'] }), 3000);
        }
    },
    { immediate: true },
);
onUnmounted(() => clearInterval(poll));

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

const open = ref(false);
const source = ref<Source>('csv');
const starting = ref(false);

function openImport() {
    source.value = 'csv';
    csv.value = { file: null, updateExisting: true, list: '' };
    mapping.value = [];
    errors.value = {};
    open.value = true;
}

function start() {
    if (source.value === 'csv') {
        startCsv();
        return;
    }
    if (source.value === 'hubspot') {
        post('/settings/imports/hubspot', hubspot.value);
        return;
    }
    post('/settings/imports/sendy', sendy.value);
}

async function cancelImport(item: Import) {
    const approved = await confirm({
        title: `Cancel ${item.name}?`,
        description: `Records saved so far stay. The rest of the ${sources[item.source].label} import is skipped.`,
        confirmLabel: 'Cancel import',
    });
    if (approved) {
        router.post(`/settings/imports/${item.id}/cancellation`, {}, { preserveScroll: true });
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
    router.post('/settings/imports/sendy/connection', sendy.value, {
        preserveScroll: true,
        onBefore: () => {
            errors.value = {};
        },
        onError: (fieldErrors) => (errors.value = fieldErrors),
        onFinish: () => (testing.value = false),
    });
}

const csv = ref({ file: null as File | null, updateExisting: true, list: '' });
const listOptions = ref(props.lists.map((list) => list.name));
const mapping = ref<{ column: string; sample: string; field: string }[]>([]);
const errors = ref<Record<string, string>>({});

const aliases: Record<string, string> = {
    emailaddress: 'email',
    email: 'email',
    fullname: 'name',
    name: 'name',
    firstname: 'first_name',
    lastname: 'last_name',
    surname: 'last_name',
    jobtitle: 'job_title',
    title: 'job_title',
    company: 'company',
    companyname: 'company',
    organization: 'company',
    lifecyclestage: 'lifecycle_stage',
    stage: 'lifecycle_stage',
    tags: 'tags',
    source: 'source',
};

function guessField(column: string, taken: Set<string>): string {
    const key = column.toLowerCase().replace(/[^a-z0-9]/g, '');
    const custom = props.fields.find(
        (field) =>
            field.value.startsWith('custom.') &&
            field.label
                .replace('Custom field: ', '')
                .toLowerCase()
                .replace(/[^a-z0-9]/g, '') === key,
    );
    const field = aliases[key] || custom?.value || 'skip';

    return field !== 'skip' && taken.has(field) ? 'skip' : field;
}

watch(
    () => csv.value.file,
    async (file) => {
        mapping.value = [];
        if (!file) {
            return;
        }
        const { header, sample } = await readPreview(file);
        const taken = new Set<string>();
        mapping.value = header.map((column, index) => {
            const field = guessField(column, taken);
            taken.add(field);

            return { column, sample: sample[index] || '', field };
        });
    },
);

function createList(name: string) {
    listOptions.value.push(name);
    csv.value.list = name;
}

function validateCsv(state: typeof csv.value): FormError[] {
    if (!state.file) {
        return [{ name: 'file', message: 'Choose a CSV file.' }];
    }
    if (mapping.value.filter((row) => row.field === 'email').length !== 1) {
        return [{ name: 'mapping', message: 'Map one column to Email.' }];
    }

    return [];
}

function post(url: string, data: Record<string, unknown>) {
    starting.value = true;
    router.post(url, data as Record<string, FormDataConvertible>, {
        preserveScroll: true,
        onError: (fieldErrors) => (errors.value = fieldErrors),
        onSuccess: () => (open.value = false),
        onFinish: () => (starting.value = false),
    });
}

function startCsv() {
    const list = props.lists.find((item) => item.name === csv.value.list);
    starting.value = true;
    router.post(
        '/settings/imports/csv',
        {
            file: csv.value.file,
            mapping: JSON.stringify(mapping.value.map((row) => row.field)),
            update_existing: csv.value.updateExisting,
            list_id: list ? list.id : null,
            new_list: !list && csv.value.list ? csv.value.list : '',
        },
        {
            forceFormData: true,
            preserveScroll: true,
            onError: (fieldErrors) => (errors.value = fieldErrors),
            onSuccess: () => (open.value = false),
            onFinish: () => (starting.value = false),
        },
    );
}
</script>

<template>
    <Head title="Imports" />

    <SettingsLayout>
        <div>
            <SettingsSection
                title="History"
                description="Importing contacts leaves their email preferences unchanged. Review the opt-in setting in General before sending a broadcast."
                stacked
            >
                <template #actions>
                    <UButton label="Start an import" icon="i-lucide-upload" @click="openImport" />
                </template>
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
                                    v-if="['running', 'stalled'].includes(row.original.status)"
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
                            <div v-if="row.original.started_by" class="text-xs text-muted">
                                {{ row.original.started_by.name }}
                            </div>
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end">
                                <UButton
                                    v-if="['running', 'stalled'].includes(row.original.status)"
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
                            <p class="text-sm text-muted">No imports yet. Start one to bring in contacts.</p>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="open"
        title="Start an import"
        :ui="{ content: 'sm:max-w-2xl', footer: source === 'sendy' ? 'justify-between' : 'justify-end' }"
    >
        <template #body>
            <UFormField label="Import from" class="mb-5">
                <USelect
                    v-model="source"
                    :items="sourceItems"
                    value-key="value"
                    :icon="sources[source].icon"
                    class="w-full sm:w-64"
                />
            </UFormField>

            <UForm
                v-if="source === 'hubspot'"
                id="import-form"
                :state="hubspot"
                :validate="validateHubspot"
                class="flex flex-col gap-5"
                @submit="start"
            >
                <UFormField
                    label="Private app access token"
                    name="token"
                    :error="errors.token"
                    help="Create a private app in HubSpot with read access to CRM objects, lists and owners."
                    required
                >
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
                <UFormField label="What to import" name="parts" :error="errors.parts">
                    <UCheckboxGroup
                        v-model="hubspot.parts"
                        :items="hubspotOptions"
                        :ui="{ fieldset: 'grid grid-cols-2 gap-2' }"
                    />
                </UFormField>
            </UForm>

            <UForm
                v-else-if="source === 'sendy'"
                id="import-form"
                :state="sendy"
                :validate="validateSendy"
                class="grid grid-cols-3 gap-4"
                @submit="start"
            >
                <UFormField label="Host" name="host" :error="errors.host" class="col-span-3 sm:col-span-2" required>
                    <UInput
                        v-model="sendy.host"
                        placeholder="db.internal.example.com"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                    />
                </UFormField>
                <UFormField label="Port" name="port" :error="errors.port" class="col-span-3 sm:col-span-1">
                    <UInputNumber
                        v-model="sendy.port"
                        :min="1"
                        :max="65535"
                        :format-options="{ useGrouping: false }"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Database" name="database" :error="errors.database" class="col-span-3" required>
                    <UInput v-model="sendy.database" class="w-full" autocomplete="off" spellcheck="false" />
                </UFormField>
                <UFormField
                    label="Username"
                    name="username"
                    :error="errors.username"
                    class="col-span-3 sm:col-span-1"
                    required
                >
                    <UInput v-model="sendy.username" class="w-full" autocomplete="off" spellcheck="false" />
                </UFormField>
                <UFormField
                    label="Password"
                    name="password"
                    :error="errors.password"
                    class="col-span-3 sm:col-span-2"
                    required
                >
                    <UInput v-model="sendy.password" type="password" class="w-full" autocomplete="new-password" />
                </UFormField>
            </UForm>

            <UForm
                v-else
                id="import-form"
                :state="csv"
                :validate="validateCsv"
                class="flex flex-col gap-5"
                @submit="start"
            >
                <UFormField name="file" :error="errors.file">
                    <UFileUpload
                        v-model="csv.file"
                        accept=".csv"
                        label="Drop a CSV file here"
                        description="The first row must hold column names."
                        class="min-h-32 w-full"
                    />
                </UFormField>

                <UFormField name="mapping" :error="errors.mapping">
                    <h3 class="text-sm font-medium text-highlighted">Map columns</h3>
                    <template v-if="csv.file">
                        <p class="text-xs text-muted">
                            Preview from <span translate="no">{{ csv.file.name }}</span>. One column must map to Email.
                        </p>
                        <div class="mt-3 divide-y divide-default rounded-md border border-default">
                            <div
                                v-for="(row, index) in mapping"
                                :key="index"
                                class="grid grid-cols-1 gap-1.5 px-3 py-2 text-sm sm:grid-cols-[1fr_1fr_14rem] sm:items-center sm:gap-3"
                            >
                                <span class="font-medium text-highlighted" translate="no">{{ row.column }}</span>
                                <span class="truncate font-mono text-xs text-muted" translate="no">
                                    {{ row.sample }}
                                </span>
                                <USelect
                                    v-model="row.field"
                                    :items="fields"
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
                    <UCheckbox v-model="csv.updateExisting" label="Update contacts that already exist" />
                    <UFormField
                        label="Add every imported contact to a static list"
                        name="list_id"
                        hint="Optional"
                        :error="errors.list_id || errors.new_list"
                    >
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
            <UButton
                v-if="source === 'sendy'"
                label="Test connection"
                color="neutral"
                variant="outline"
                icon="i-lucide-plug"
                :loading="testing"
                @click="testConnection"
            />
            <div class="flex gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="open = false" />
                <UButton type="submit" form="import-form" label="Start import" :loading="starting" />
            </div>
        </template>
    </UModal>
</template>
