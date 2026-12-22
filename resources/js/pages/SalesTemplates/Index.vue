<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { useTimeoutFn } from '@vueuse/core';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime } from '@/lib/format';

interface Template {
    id: number;
    name: string;
    subject: string;
    owner: { id: number; name: string } | null;
    shared: boolean;
    version: number | null;
    unpublished: boolean;
    tags: string[];
    has_rules: boolean;
    updated_at: string;
    can_edit: boolean;
    match: { tags: string[] | null; rules: boolean } | null;
}

interface ContactOption {
    id: number;
    name: string;
    email: string;
}

const props = defineProps<{
    filters: { view: 'bank' | 'mine'; search: string; contact: number };
    counts: { bank: number; mine: number };
    templates: Template[];
    contact: { id: number; name: string } | null;
    canCreateShared: boolean;
    contactOptions?: ContactOption[];
}>();

const confirm = useConfirm();

const view = ref(props.filters.view);
const search = ref(props.filters.search);
const contactId = ref(props.contact ? props.contact.id : undefined);
const contactSearch = ref('');
const picked = ref(props.contact ? { id: props.contact.id, name: props.contact.name, email: '' } : null);

const views = computed(() => [
    { label: `Bank (${props.counts.bank})`, value: 'bank' },
    { label: `Mine (${props.counts.mine})`, value: 'mine' },
]);

function query() {
    const params: Record<string, string | number> = { view: view.value };
    if (search.value.trim() !== '') {
        params.search = search.value.trim();
    }
    if (contactId.value) {
        params.contact = contactId.value;
    }
    return params;
}

function reload() {
    router.get('/sales-templates', query(), { preserveState: true, preserveScroll: true, replace: true });
}

watch(view, reload);

const { start: searchSoon } = useTimeoutFn(reload, 300, { immediate: false });
watch(search, () => searchSoon());

watch(contactId, (id) => {
    const option = (props.contactOptions || []).find((item) => item.id === id);
    picked.value = option || null;
    reload();
});

const { start: loadContacts } = useTimeoutFn(
    () => router.reload({ only: ['contactOptions'], data: { contact_search: contactSearch.value }, preserveUrl: true }),
    250,
    { immediate: false },
);
watch(contactSearch, () => loadContacts());

const contactItems = computed(() => {
    const options = (props.contactOptions || []).map((option) => ({
        value: option.id,
        label: option.name,
        description: option.email,
    }));
    if (picked.value && !options.some((option) => option.value === picked.value?.id)) {
        options.unshift({ value: picked.value.id, label: picked.value.name, description: picked.value.email });
    }
    return options;
});

const columns = computed(() => {
    const list: TableColumn<Template>[] = [
        { accessorKey: 'name', header: 'Name' },
        { accessorKey: 'subject', header: 'Subject' },
        { id: 'tags', header: 'Recommended for' },
        { id: 'version', header: 'Version' },
        { id: 'owner', header: 'Owner' },
        { accessorKey: 'updated_at', header: 'Updated' },
        { id: 'actions' },
    ];
    if (props.contact) {
        list.splice(1, 0, { id: 'match', header: `Fit for ${props.contact.name}` });
    }
    return list;
});

function create(shared: boolean) {
    router.post('/sales-templates', { shared });
}

const newItems: DropdownMenuItem[] = [
    { label: 'Private template', icon: 'i-lucide-lock', onSelect: () => create(false) },
    { label: 'Template in the bank', icon: 'i-lucide-library', onSelect: () => create(true) },
];

async function destroy(template: Template) {
    const ok = await confirm({
        title: `Delete ${template.name}?`,
        description: "The template and its versions are removed. This can't be undone.",
        confirmLabel: 'Delete template',
        color: 'error',
    });
    if (ok) {
        router.delete(`/sales-templates/${template.id}`, { preserveScroll: true });
    }
}

async function share(template: Template) {
    const confirmed = await confirm({
        title: `Share ${template.name} to the bank?`,
        description: "Everyone can use it in sequences and copy it. It can't be made private or deleted afterwards.",
        confirmLabel: 'Share to the bank',
        color: 'primary',
    });
    if (confirmed) {
        router.post(`/sales-templates/${template.id}/share`, {}, { preserveScroll: true });
    }
}

function actions(template: Template): DropdownMenuItem[] {
    const items: DropdownMenuItem[] = [
        template.can_edit
            ? { label: 'Edit', icon: 'i-lucide-pencil', to: `/sales-templates/${template.id}/edit` }
            : { label: 'View', icon: 'i-lucide-eye', to: `/sales-templates/${template.id}` },
    ];
    if (template.version !== null || template.can_edit) {
        items.push({
            label: 'Copy to my templates',
            icon: 'i-lucide-copy',
            onSelect: () => router.post(`/sales-templates/${template.id}/copy`),
        });
    }
    if (template.can_edit && !template.shared) {
        items.push({
            label: 'Share to the bank',
            icon: 'i-lucide-library',
            disabled: template.version === null,
            description: template.version === null ? 'Publish it first.' : undefined,
            onSelect: () => share(template),
        });
        items.push({ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => destroy(template) });
    }
    return items;
}

function href(template: Template) {
    return template.can_edit ? `/sales-templates/${template.id}/edit` : `/sales-templates/${template.id}`;
}
</script>

<template>
    <Head title="Sales templates" />

    <PageHeader title="Sales templates">
        <template #actions>
            <UDropdownMenu v-if="canCreateShared" :items="newItems" :content="{ align: 'end' }">
                <UButton label="New template" icon="i-lucide-plus" trailing-icon="i-lucide-chevron-down" />
            </UDropdownMenu>
            <UButton v-else label="New template" icon="i-lucide-plus" @click="create(false)" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-3">
            <UTabs v-model="view" :items="views" :content="false" class="w-fit" />
            <UInput
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name or subject…"
                aria-label="Search templates"
                class="w-full sm:w-64"
            />
            <USelectMenu
                v-model="contactId"
                v-model:search-term="contactSearch"
                :items="contactItems"
                value-key="value"
                placeholder="Recommend for a contact…"
                icon="i-lucide-user-search"
                ignore-filter
                clear
                class="w-full sm:w-72"
                aria-label="Recommend for a contact"
                @update:open="(open: boolean) => open && loadContacts()"
            />
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="templates" :columns="columns">
                <template #name-cell="{ row }">
                    <div class="flex items-center gap-2">
                        <Link :href="href(row.original)" class="font-medium text-highlighted hover:underline">
                            {{ row.original.name }}
                        </Link>
                        <UBadge
                            v-if="view === 'mine'"
                            :label="row.original.shared ? 'In the bank' : 'Private'"
                            :color="row.original.shared ? 'primary' : 'neutral'"
                            variant="subtle"
                            size="sm"
                        />
                    </div>
                </template>
                <template #match-cell="{ row }">
                    <div v-if="row.original.match" class="flex flex-wrap gap-1">
                        <UBadge
                            v-for="tag in row.original.match.tags || []"
                            :key="tag"
                            :label="tag"
                            color="success"
                            variant="subtle"
                            size="sm"
                        />
                        <UBadge
                            v-if="row.original.match.rules"
                            label="Field rules"
                            color="success"
                            variant="subtle"
                            size="sm"
                        />
                    </div>
                    <span v-else class="text-muted">No match</span>
                </template>
                <template #subject-cell="{ row }">
                    <span class="text-muted">{{ row.original.subject }}</span>
                </template>
                <template #tags-cell="{ row }">
                    <div class="flex flex-wrap gap-1">
                        <UBadge
                            v-for="tag in row.original.tags"
                            :key="tag"
                            :label="tag"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                        <UBadge
                            v-if="row.original.has_rules"
                            label="Field rules"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                    </div>
                </template>
                <template #version-cell="{ row }">
                    <div class="flex flex-col">
                        <span v-if="row.original.version" class="tabular-nums">Version {{ row.original.version }}</span>
                        <span v-else class="text-muted">Not published</span>
                        <span
                            v-if="row.original.can_edit && row.original.version && row.original.unpublished"
                            class="text-xs text-warning"
                        >
                            Unpublished changes
                        </span>
                    </div>
                </template>
                <template #owner-cell="{ row }">
                    {{ row.original.owner ? row.original.owner.name : '' }}
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="tabular-nums">{{ formatDateTime(row.original.updated_at) }}</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu
                            :items="actions(row.original)"
                            :content="{ align: 'end' }"
                            :ui="{ content: 'w-60' }"
                        >
                            <UButton
                                icon="i-lucide-ellipsis"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Actions for ${row.original.name}`"
                            />
                        </UDropdownMenu>
                    </div>
                </template>

                <template #empty>
                    <div v-if="search" class="flex flex-col items-center gap-3 py-6">
                        <p class="text-sm text-muted">No templates match this search.</p>
                        <UButton
                            label="Clear search"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="search = ''"
                        />
                    </div>
                    <p v-else-if="view === 'bank'" class="py-6 text-center text-sm text-muted">
                        The bank is empty. Publish a template and share it to add it here.
                    </p>
                    <div v-else class="flex flex-col items-center gap-3 py-6">
                        <p class="text-sm text-muted">You have no templates yet.</p>
                        <UButton label="New template" icon="i-lucide-plus" size="sm" @click="create(false)" />
                    </div>
                </template>
            </UTable>
        </div>
    </section>
</template>
