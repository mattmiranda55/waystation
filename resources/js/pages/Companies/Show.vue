<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, router, useForm, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CustomFieldInputs from '@/components/CustomFieldInputs.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import SuppressedIcon from '@/components/SuppressedIcon.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber, lifecycleStages, plural } from '@/lib/format';
import type { CustomFieldInput, LifecycleStage } from '@/types';

interface CompanyContact {
    id: number;
    name: string;
    email: string;
    job_title: string | null;
    lifecycle_stage: LifecycleStage;
    owner: { id: number; name: string } | null;
    last_activity_at: string | null;
    suppressed: boolean;
}

interface OrgChartContact {
    id: number;
    name: string;
    job_title: string | null;
    reports_to_id: number | null;
}

interface ChartRow {
    contact: OrgChartContact;
    root: boolean;
    last: boolean;
    guides: boolean[];
    reports: number;
}

const props = defineProps<{
    company: {
        id: number;
        name: string;
        domain: string | null;
        owner: { id: number; name: string } | null;
        created_at: string;
        contacts_count: number;
        custom: Record<string, string>;
    };
    can_edit: boolean;
    fields: CustomFieldInput[];
    owners: { id: number; name: string }[];
    stageCounts: { stage: LifecycleStage; count: number }[];
    contacts: CompanyContact[];
    orgChart: OrgChartContact[];
    activity: { id: number; contact: { id: number; name: string }; title: string; at: string }[];
}>();

const chartRows = computed(() => {
    const ids = props.orgChart.map((contact) => contact.id);
    const parentOf = (contact: OrgChartContact) =>
        contact.reports_to_id !== null && ids.includes(contact.reports_to_id) ? contact.reports_to_id : null;

    const rows: ChartRow[] = [];
    const walk = (parent: number | null, guides: boolean[]) => {
        const children = props.orgChart.filter((contact) => parentOf(contact) === parent);
        children.forEach((contact, index) => {
            const last = index === children.length - 1;
            const reports = props.orgChart.filter((other) => parentOf(other) === contact.id).length;
            rows.push({ contact, root: parent === null, last, guides, reports });
            walk(contact.id, parent === null ? [] : [...guides, !last]);
        });
    };
    walk(null, []);

    return rows;
});

const columns: TableColumn<CompanyContact>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'job_title', header: 'Job title' },
    { accessorKey: 'lifecycle_stage', header: 'Lifecycle stage' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];

const confirm = useConfirm();
const user = usePage().props.auth.user;

const editOpen = ref(false);
const editing = ref(false);
const editErrors = ref<Record<string, string>>({});
const edit = ref(currentDetails());

function currentDetails() {
    return {
        name: props.company.name,
        domain: props.company.domain ?? '',
        owner_id: props.company.owner?.id ?? null,
        custom_fields: Object.fromEntries(props.fields.map((field) => [field.key, field.value])),
    };
}

function openEdit() {
    edit.value = currentDetails();
    editErrors.value = {};
    editOpen.value = true;
}

function validateEdit(state: typeof edit.value): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Enter a name for the company.' }];
}

function saveCompany() {
    router.patch(`/companies/${props.company.id}`, edit.value, {
        preserveScroll: true,
        preserveState: true,
        onStart: () => (editing.value = true),
        onFinish: () => (editing.value = false),
        onError: (errors) => (editErrors.value = errors),
        onSuccess: () => (editOpen.value = false),
    });
}

async function deleteCompany() {
    const confirmed = await confirm({
        title: `Delete ${props.company.name}?`,
        description: 'Its contacts stay in Waystation with no company. Notes on them are kept.',
        confirmLabel: 'Delete company',
    });
    if (confirmed) {
        router.delete(`/companies/${props.company.id}`);
    }
}

const contactOpen = ref(false);
const newContact = useForm({
    email: '',
    name: '',
    job_title: '',
    owner_id: user?.id,
    lifecycle_stage: 'lead',
    company_id: props.company.id,
});
const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

function validateContact(): FormError[] {
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(newContact.email)
        ? []
        : [{ name: 'email', message: 'Enter a full email address, like name@company.com.' }];
}
</script>

<template>
    <Head :title="company.name" />

    <PageHeader :title="company.name" :back="{ href: '/companies', label: 'Companies' }">
        <template #meta>
            <p v-if="company.domain" class="mt-1 flex items-center gap-2 text-sm text-muted">
                <UIcon name="i-lucide-globe" class="size-4" />
                <span class="font-mono" translate="no">{{ company.domain }}</span>
            </p>
        </template>
        <template #actions>
            <template v-if="can_edit">
                <UButton
                    label="Delete company"
                    icon="i-lucide-trash-2"
                    color="error"
                    variant="ghost"
                    @click="deleteCompany"
                />
                <UButton
                    label="Edit company"
                    icon="i-lucide-pencil"
                    color="neutral"
                    variant="outline"
                    @click="openEdit"
                />
            </template>
            <UButton label="Add contact" icon="i-lucide-user-plus" @click="contactOpen = true" />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-[320px_1fr]">
        <aside class="flex flex-col gap-4">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Details</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Domain</dt>
                        <dd v-if="company.domain" class="font-mono text-xs leading-5">{{ company.domain }}</dd>
                        <dd v-else class="text-muted">None</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Owner</dt>
                        <dd v-if="company.owner">{{ company.owner.name }}</dd>
                        <dd v-else class="text-muted">Unassigned</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Contacts</dt>
                        <dd class="tabular-nums">{{ formatNumber(company.contacts_count) }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Created</dt>
                        <dd>{{ formatDate(company.created_at) }}</dd>
                    </div>
                    <div
                        v-for="(value, key) in company.custom"
                        :key="key"
                        class="flex justify-between gap-4 px-4 py-2.5"
                    >
                        <dt class="text-muted">{{ key }}</dt>
                        <dd>{{ value }}</dd>
                    </div>
                </dl>
            </UCard>

            <UCard>
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Contacts by lifecycle stage</h2>
                </template>
                <ul class="flex flex-col gap-2 text-sm">
                    <li v-for="row in stageCounts" :key="row.stage" class="flex items-center justify-between">
                        <StatusBadge :tone="lifecycleStages[row.stage].tone">
                            {{ lifecycleStages[row.stage].label }}
                        </StatusBadge>
                        <span class="tabular-nums">{{ formatNumber(row.count) }}</span>
                    </li>
                </ul>
            </UCard>
        </aside>

        <section class="flex min-w-0 flex-col gap-6">
            <div class="flex flex-col gap-3">
                <div class="flex items-center justify-between">
                    <h2 class="text-sm font-semibold text-highlighted">Contacts</h2>
                    <Link :href="`/contacts?companies[]=${company.id}`" class="text-sm text-primary hover:underline">
                        View all {{ formatNumber(company.contacts_count) }}
                    </Link>
                </div>
                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="contacts" :columns="columns" :ui="{ td: 'py-2.5' }">
                        <template #name-cell="{ row }">
                            <span class="flex items-center gap-1.5">
                                <Link
                                    :href="`/contacts/${row.original.id}`"
                                    class="font-medium text-highlighted hover:underline"
                                >
                                    {{ row.original.name }}
                                </Link>
                                <SuppressedIcon v-if="row.original.suppressed" />
                            </span>
                            <span class="block font-mono text-xs text-muted" translate="no">
                                {{ row.original.email }}
                            </span>
                        </template>
                        <template #job_title-cell="{ row }">
                            <span v-if="row.original.job_title">{{ row.original.job_title }}</span>
                            <span v-else class="text-muted">None</span>
                        </template>
                        <template #lifecycle_stage-cell="{ row }">
                            <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                                {{ lifecycleStages[row.original.lifecycle_stage].label }}
                            </StatusBadge>
                        </template>
                        <template #owner-cell="{ row }">
                            <span v-if="row.original.owner" class="flex items-center gap-2">
                                <UAvatar :alt="row.original.owner.name" size="2xs" />
                                {{ row.original.owner.name }}
                            </span>
                            <span v-else class="text-muted">Unassigned</span>
                        </template>
                        <template #last_activity_at-cell="{ row }">
                            <span v-if="!row.original.last_activity_at" class="text-muted">None</span>
                            <time v-else :datetime="row.original.last_activity_at" class="text-muted tabular-nums">
                                {{ formatDateTime(row.original.last_activity_at) }}
                            </time>
                        </template>
                        <template #empty>
                            <div class="flex flex-col items-center gap-3">
                                <p class="text-sm text-muted">No contacts at {{ company.name }} yet.</p>
                                <UButton
                                    label="Add contact"
                                    icon="i-lucide-user-plus"
                                    size="sm"
                                    @click="contactOpen = true"
                                />
                            </div>
                        </template>
                    </UTable>
                </div>
            </div>

            <div class="flex flex-col gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Org chart</h2>
                <p
                    v-if="!orgChart.length"
                    class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
                >
                    No contacts at {{ company.name }} yet. Add a contact to start the org chart.
                </p>
                <ul
                    v-else
                    class="rounded-md border border-default bg-default px-3 py-2 sm:px-4"
                    :aria-label="`Org chart for ${company.name}`"
                >
                    <li v-for="row in chartRows" :key="row.contact.id" class="flex items-stretch">
                        <span v-for="(guide, index) in row.guides" :key="index" class="relative w-7 shrink-0">
                            <span
                                v-if="guide"
                                class="absolute inset-y-0 left-3.5 w-px bg-(--ui-border-accented)"
                                aria-hidden="true"
                            />
                        </span>
                        <span v-if="!row.root" class="relative w-7 shrink-0" aria-hidden="true">
                            <span
                                class="absolute top-0 left-3.5 w-px bg-(--ui-border-accented)"
                                :class="row.last ? 'h-1/2' : 'h-full'"
                            />
                            <span class="absolute top-1/2 right-0 left-3.5 h-px bg-(--ui-border-accented)" />
                        </span>
                        <span class="relative flex w-7 shrink-0 items-center">
                            <span
                                v-if="row.reports"
                                class="absolute top-1/2 bottom-0 left-3.5 w-px bg-(--ui-border-accented)"
                                aria-hidden="true"
                            />
                            <UAvatar :alt="row.contact.name" size="sm" class="relative" />
                        </span>
                        <div class="flex min-w-0 flex-1 items-center justify-between gap-3 py-2 pl-3">
                            <div class="min-w-0">
                                <Link
                                    :href="`/contacts/${row.contact.id}`"
                                    class="block truncate text-sm font-medium text-highlighted hover:underline"
                                >
                                    {{ row.contact.name }}
                                </Link>
                                <div v-if="row.contact.job_title" class="truncate text-xs text-muted">
                                    {{ row.contact.job_title }}
                                </div>
                                <div v-else class="text-xs text-muted">No job title</div>
                            </div>
                            <span v-if="row.reports" class="hidden shrink-0 text-xs text-muted sm:inline">
                                {{ plural(row.reports, 'direct report') }}
                            </span>
                        </div>
                    </li>
                </ul>
            </div>

            <div class="flex flex-col gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Recent activity</h2>
                <p
                    v-if="!activity.length"
                    class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
                >
                    No activity at this company yet.
                </p>
                <ul v-else class="divide-y divide-default rounded-md border border-default bg-default text-sm">
                    <li
                        v-for="item in activity"
                        :key="item.id"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <span class="min-w-0 truncate">
                            <Link
                                :href="`/contacts/${item.contact.id}`"
                                class="font-medium text-highlighted hover:underline"
                            >
                                {{ item.contact.name }}
                            </Link>
                            {{ ' ' }}
                            <span class="text-muted">{{ item.title }}</span>
                        </span>
                        <time :datetime="item.at" class="shrink-0 text-xs text-muted tabular-nums">
                            {{ formatDateTime(item.at) }}
                        </time>
                    </li>
                </ul>
            </div>
        </section>
    </div>

    <UModal v-model:open="editOpen" title="Edit company" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="edit-company"
                :state="edit"
                :validate="validateEdit"
                class="flex flex-col gap-4"
                @submit="saveCompany"
            >
                <UFormField label="Name" name="name" required :error="editErrors.name">
                    <UInput v-model="edit.name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Domain" name="domain" :error="editErrors.domain">
                    <UInput
                        v-model="edit.domain"
                        autocomplete="off"
                        spellcheck="false"
                        placeholder="company.com"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Owner" name="owner_id" :error="editErrors.owner_id">
                    <USelectMenu
                        v-model="edit.owner_id"
                        :items="owners"
                        value-key="id"
                        label-key="name"
                        placeholder="Unassigned"
                        clear
                        class="w-full"
                    />
                </UFormField>
                <CustomFieldInputs v-model="edit.custom_fields" :fields="fields" :errors="editErrors" />
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="editOpen = false" />
            <UButton type="submit" form="edit-company" label="Save company" :loading="editing" />
        </template>
    </UModal>

    <UModal
        v-model:open="contactOpen"
        title="New contact"
        :description="`At ${company.name}`"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="new-contact"
                :state="newContact"
                :validate="validateContact"
                class="flex flex-col gap-4"
                @submit="newContact.post('/contacts')"
            >
                <UFormField label="Email" name="email" required :error="newContact.errors.email">
                    <UInput
                        v-model="newContact.email"
                        type="email"
                        autocomplete="off"
                        spellcheck="false"
                        :placeholder="`name@${company.domain ?? 'company.com'}`"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Name" name="name" :error="newContact.errors.name">
                    <UInput v-model="newContact.name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Job title" name="job_title" :error="newContact.errors.job_title">
                    <UInput v-model="newContact.job_title" autocomplete="off" class="w-full" />
                </UFormField>
                <div class="grid grid-cols-2 gap-4">
                    <UFormField label="Owner" name="owner_id" :error="newContact.errors.owner_id">
                        <USelect
                            v-model="newContact.owner_id"
                            :items="owners"
                            value-key="id"
                            label-key="name"
                            class="w-full"
                        />
                    </UFormField>
                    <UFormField label="Lifecycle stage" name="lifecycle_stage">
                        <USelect
                            v-model="newContact.lifecycle_stage"
                            :items="stageOptions"
                            value-key="value"
                            class="w-full"
                        />
                    </UFormField>
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="contactOpen = false" />
            <UButton type="submit" form="new-contact" label="Create contact" :loading="newContact.processing" />
        </template>
    </UModal>
</template>
