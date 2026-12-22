<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import EmailFileButton from '@/components/EmailFileButton.vue';
import ExportDialog, { type ExportColumn } from '@/components/ExportDialog.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import SuppressedIcon from '@/components/SuppressedIcon.vue';
import TablePagination from '@/components/TablePagination.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber, lifecycleStages, plural } from '@/lib/format';
import { useServerTable } from '@/lib/serverTable';
import type { LifecycleStage, Paginated } from '@/types';
import { useCanManageMarketing } from '@/lib/roles';

interface Member {
    id: number;
    name: string;
    email: string;
    company: string | null;
    lifecycle_stage: LifecycleStage;
    joined_at: string;
    suppressed: boolean;
}

interface MembershipEvent {
    id: number;
    contact: { id: number | null; name: string; email: string };
    action: 'joined' | 'left';
    via: string;
    user: { id: number; name: string } | null;
    at: string;
}

const canManage = useCanManageMarketing();
const props = defineProps<{
    filters: { search: string };
    list: {
        id: number;
        name: string;
        description: string | null;
        member_count: number;
        owner: { id: number; name: string };
        created_at: string;
        used_by: { id: number; name: string; status: string }[];
        drips: { id: number; name: string; status: string }[];
    };
    stats: {
        joined_30d: number;
        left_30d: number;
        suppressed: number;
        growth: { label: string; count: number }[];
    };
    members: Paginated & { data: Member[] };
    history: MembershipEvent[];
    exportColumns: ExportColumn[];
}>();

const toast = useToast();
const confirm = useConfirm();

const editOpen = ref(false);
const editForm = useForm({ name: props.list.name, description: props.list.description ?? '' });

function saveList() {
    editForm.put(`/lists/${props.list.id}`, {
        preserveScroll: true,
        onSuccess: () => (editOpen.value = false),
    });
}

async function deleteList() {
    const approved = await confirm({
        title: `Delete ${props.list.name}?`,
        description: `${plural(props.list.member_count, 'contact')} leave the list. The contacts themselves stay. This can't be undone.`,
        confirmLabel: 'Delete list',
    });
    if (approved) {
        router.delete(`/lists/${props.list.id}`);
    }
}

const emailActions = [
    {
        label: 'Broadcast',
        icon: 'i-lucide-send',
        onSelect: () => router.post('/broadcasts', { list_id: props.list.id }),
    },
    {
        label: 'Drip campaign',
        icon: 'i-lucide-droplets',
        onSelect: () => router.post('/drip-campaigns', { list_id: props.list.id }),
    },
];

const listActions = [
    [
        {
            label: 'Edit list',
            icon: 'i-lucide-pencil',
            onSelect: () => {
                editForm.name = props.list.name;
                editForm.description = props.list.description ?? '';
                editForm.clearErrors();
                editOpen.value = true;
            },
        },
    ],
    [{ label: 'Delete list', icon: 'i-lucide-trash-2', color: 'error' as const, onSelect: deleteList }],
];

const tab = ref('members');
const tabs = [
    { label: 'Members', value: 'members', icon: 'i-lucide-users' },
    { label: 'History', value: 'history', icon: 'i-lucide-history' },
];

const search = ref(props.filters.search);

const { page, perPage, rowSelection, selectedIds, getRowId } = useServerTable({
    url: () => `/lists/${props.list.id}`,
    page: props.members.page,
    perPage: props.members.per_page,
    sort: '',
    search,
    filters: {},
});

const netChange = computed(() => props.stats.joined_30d - props.stats.left_30d);

function signed(value: number) {
    if (value > 0) {
        return `+${formatNumber(value)}`;
    }

    return formatNumber(value);
}

const columns: TableColumn<Member>[] = [
    { id: 'select' },
    { accessorKey: 'name', header: 'Contact' },
    { accessorKey: 'company', header: 'Company' },
    { accessorKey: 'lifecycle_stage', header: 'Stage' },
    { accessorKey: 'joined_at', header: 'Joined list' },
];

const exportOpen = ref(false);

async function removeSelected() {
    const count = selectedIds.value.length;
    const confirmed = await confirm({
        title: `Remove ${plural(count, 'contact')} from ${props.list.name}?`,
        description:
            props.list.drips.length > 0
                ? 'The contacts stay in Waystation, and the removal is kept in the list history. Their drip campaigns stop, and adding them back won’t restart them.'
                : 'The contacts stay in Waystation, and the removal is kept in the list history.',
        confirmLabel: `Remove ${plural(count, 'contact')}`,
        color: 'error',
    });
    if (!confirmed) {
        return;
    }
    router.delete(`/lists/${props.list.id}/members`, {
        data: { contacts: selectedIds.value },
        preserveScroll: true,
        onSuccess: () => (rowSelection.value = {}),
        onError: (errors) => toast.add({ title: Object.values(errors)[0], color: 'error' }),
    });
}

const addOpen = ref(false);
const addForm = useForm({ emails: '' });
const addEmails = computed(() => addForm.emails.split(/[\s,;]+/).filter((line) => line !== ''));
const addCount = computed(() => addEmails.value.length);
const addError = computed(() => {
    const key = Object.keys(addForm.errors).find((name) => name.startsWith('emails'));
    if (!key) {
        return undefined;
    }

    return addForm.errors[key as 'emails'];
});

function addContacts() {
    addForm
        .transform(() => ({ emails: addEmails.value }))
        .post(`/lists/${props.list.id}/members`, {
            preserveScroll: true,
            onSuccess: () => {
                addOpen.value = false;
                addForm.reset();
            },
        });
}

function appendEmails(emails: string[]) {
    addForm.emails = [addForm.emails.trim(), ...emails].filter((line) => line !== '').join('\n');
}
</script>

<template>
    <Head :title="list.name" />

    <PageHeader
        :title="list.name"
        :description="list.description"
        :back="{ href: '/lists', label: 'Lists and segments' }"
    >
        <template #badges><StatusBadge tone="neutral">Static list</StatusBadge></template>
        <template #meta>
            <p class="mt-2 text-xs text-muted">
                Owned by {{ list.owner.name }}. Created
                <time :datetime="list.created_at">{{ formatDate(list.created_at) }}</time>.
                <template v-if="list.used_by.length">
                    Used by
                    <template v-for="(broadcast, index) in list.used_by" :key="broadcast.id">
                        <Link :href="`/broadcasts/${broadcast.id}`" class="text-primary hover:underline">{{
                            broadcast.name
                        }}</Link
                        ><span>{{ index < list.used_by.length - 1 ? ', ' : '.' }}</span>
                    </template>
                </template>
                <template v-else>Not used by any broadcast.</template>
                <template v-if="list.drips.length">
                    Drip campaigns:
                    <template v-for="(drip, index) in list.drips" :key="drip.id">
                        <Link :href="`/drip-campaigns/${drip.id}`" class="text-primary hover:underline">{{
                            drip.name
                        }}</Link
                        ><span>{{ index < list.drips.length - 1 ? ', ' : '.' }}</span>
                    </template>
                </template>
            </p>
        </template>
        <template #actions>
            <UButton
                label="Export CSV"
                icon="i-lucide-download"
                color="neutral"
                variant="outline"
                @click="exportOpen = true"
            />
            <template v-if="canManage">
                <UDropdownMenu :items="emailActions" :content="{ align: 'end' }">
                    <UButton
                        label="New email"
                        icon="i-lucide-mail"
                        trailing-icon="i-lucide-chevron-down"
                        color="neutral"
                        variant="outline"
                    />
                </UDropdownMenu>
                <UButton label="Add contacts" icon="i-lucide-user-plus" @click="addOpen = true" />
                <UDropdownMenu :items="listActions" :content="{ align: 'end' }">
                    <UButton icon="i-lucide-ellipsis" color="neutral" variant="outline" aria-label="More actions" />
                </UDropdownMenu>
            </template>
        </template>
    </PageHeader>

    <section class="grid grid-cols-1 gap-3 lg:grid-cols-[2fr_1fr_1fr]">
        <StatCard label="Members" :value="formatNumber(list.member_count)" />
        <StatCard
            label="Net change, last 30 days"
            :value="signed(netChange)"
            :hint="`${formatNumber(stats.joined_30d)} joined, ${formatNumber(stats.left_30d)} left`"
        />
        <StatCard label="Suppressed members" :value="formatNumber(stats.suppressed)" />
    </section>

    <UCard>
        <template #header>
            <h2 class="text-sm font-semibold text-highlighted">List size over time</h2>
        </template>
        <UChart
            type="area"
            :data="stats.growth"
            index="label"
            :categories="[{ key: 'count', label: 'Members' }]"
            :height="180"
            :format="formatNumber"
            aria-label="List size over time"
            :aria-description="`Weekly member count since ${formatDate(list.created_at)}.`"
        />
    </UCard>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="tab" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput
                v-if="tab === 'members'"
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search name or email…"
                aria-label="Search members"
                class="w-full sm:w-64"
            />
        </div>

        <template v-if="tab === 'members'">
            <div
                v-if="selectedIds.length"
                class="flex items-center justify-between rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
            >
                <span>{{ formatNumber(selectedIds.length) }} selected</span>
                <div class="flex items-center gap-1">
                    <UButton
                        label="Remove from list"
                        icon="i-lucide-user-minus"
                        color="error"
                        variant="ghost"
                        size="sm"
                        @click="removeSelected"
                    />
                    <UButton
                        label="Export"
                        icon="i-lucide-download"
                        color="primary"
                        variant="ghost"
                        size="sm"
                        @click="exportOpen = true"
                    />
                    <UButton
                        label="Clear selection"
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        @click="rowSelection = {}"
                    />
                </div>
            </div>

            <div class="overflow-hidden rounded-md border border-default bg-default">
                <UTable
                    v-model:row-selection="rowSelection"
                    :data="members.data"
                    :columns="columns"
                    :get-row-id="getRowId"
                    :ui="{ td: 'py-2.5' }"
                >
                    <template #select-header="{ table }">
                        <UCheckbox
                            :model-value="
                                table.getIsSomePageRowsSelected() ? 'indeterminate' : table.getIsAllPageRowsSelected()
                            "
                            aria-label="Select all on this page"
                            @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                        />
                    </template>
                    <template #select-cell="{ row }">
                        <UCheckbox
                            :model-value="row.getIsSelected()"
                            :aria-label="`Select ${row.original.name}`"
                            @update:model-value="(value) => row.toggleSelected(!!value)"
                        />
                    </template>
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
                        <span class="block font-mono text-xs text-muted" translate="no">{{ row.original.email }}</span>
                    </template>
                    <template #company-cell="{ row }">
                        <span v-if="row.original.company">{{ row.original.company }}</span>
                        <span v-else class="text-muted">None</span>
                    </template>
                    <template #lifecycle_stage-cell="{ row }">
                        <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                            {{ lifecycleStages[row.original.lifecycle_stage].label }}
                        </StatusBadge>
                    </template>
                    <template #joined_at-cell="{ row }">
                        <time :datetime="row.original.joined_at" class="text-muted tabular-nums">
                            {{ formatDate(row.original.joined_at) }}
                        </time>
                    </template>
                    <template #empty>
                        <div v-if="search" class="flex flex-col items-center gap-3">
                            <p class="text-sm text-muted">No members match "{{ search }}".</p>
                            <UButton
                                label="Clear search"
                                color="neutral"
                                variant="outline"
                                size="sm"
                                @click="search = ''"
                            />
                        </div>
                        <div v-else class="flex flex-col items-center gap-3">
                            <p class="text-sm text-muted">This list has no members yet.</p>
                            <UButton
                                v-if="canManage"
                                label="Add contacts"
                                icon="i-lucide-user-plus"
                                size="sm"
                                @click="addOpen = true"
                            />
                        </div>
                    </template>
                </UTable>
                <TablePagination v-model:page="page" v-model:per-page="perPage" :total="members.total" />
            </div>
        </template>

        <template v-else>
            <p
                v-if="!history.length"
                class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
            >
                No one has joined or left this list yet.
            </p>
            <ol v-else class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
                <li v-for="event in history" :key="event.id" class="flex items-center gap-3 px-4 py-3 text-sm">
                    <span
                        class="grid size-7 shrink-0 place-items-center rounded-full"
                        :class="event.action === 'joined' ? 'bg-success/10 text-success' : 'bg-elevated text-muted'"
                    >
                        <UIcon
                            :name="event.action === 'joined' ? 'i-lucide-log-in' : 'i-lucide-log-out'"
                            class="size-3.5"
                        />
                    </span>
                    <div class="min-w-0 flex-1">
                        <Link
                            v-if="event.contact.id"
                            :href="`/contacts/${event.contact.id}`"
                            class="font-medium text-highlighted hover:underline"
                        >
                            {{ event.contact.name }}
                        </Link>
                        <span v-else class="font-medium text-highlighted">{{ event.contact.name }}</span>
                        {{ event.action === 'joined' ? 'joined' : 'left' }}
                        <span class="text-muted">
                            · {{ event.via }}<template v-if="event.user"> by {{ event.user.name }}</template>
                        </span>
                        <div class="font-mono text-xs text-muted" translate="no">
                            {{ event.contact.email }}
                        </div>
                    </div>
                    <time :datetime="event.at" class="shrink-0 text-xs text-muted tabular-nums">
                        {{ formatDateTime(event.at) }}
                    </time>
                </li>
            </ol>
        </template>
    </section>

    <ExportDialog
        v-model:open="exportOpen"
        :url="`/lists/${list.id}/export`"
        singular="member"
        :count="members.total"
        :filtered="search !== ''"
        :selected="selectedIds"
        :columns="exportColumns"
    />

    <UModal v-model:open="addOpen" title="Add contacts to this list" :ui="{ footer: 'justify-end' }">
        <template #body>
            <form id="add-contacts" class="flex flex-col gap-4" @submit.prevent="addContacts">
                <UFormField
                    label="Email addresses"
                    name="emails"
                    :hint="plural(addCount, 'address', 'addresses')"
                    :error="addError"
                >
                    <UTextarea
                        v-model="addForm.emails"
                        name="emails"
                        :rows="6"
                        placeholder="One per line, or separated by commas…"
                        spellcheck="false"
                        autocomplete="off"
                        class="w-full"
                        :ui="{ base: 'font-mono text-sm' }"
                    />
                </UFormField>
                <EmailFileButton @emails="appendEmails" />
            </form>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
            <UButton
                type="submit"
                form="add-contacts"
                :loading="addForm.processing"
                :label="addCount ? `Add ${plural(addCount, 'contact')}` : 'Add contacts'"
            />
        </template>
    </UModal>

    <UModal v-model:open="editOpen" title="Edit list" :ui="{ footer: 'justify-end' }">
        <template #body>
            <form id="edit-list" class="flex flex-col gap-4" @submit.prevent="saveList">
                <UFormField label="Name" name="name" :error="editForm.errors.name" required>
                    <UInput v-model="editForm.name" class="w-full" autofocus />
                </UFormField>
                <UFormField label="Description" name="description" :error="editForm.errors.description">
                    <UTextarea v-model="editForm.description" :rows="2" autoresize class="w-full" />
                </UFormField>
            </form>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="editOpen = false" />
            <UButton type="submit" form="edit-list" label="Save list" :loading="editForm.processing" />
        </template>
    </UModal>
</template>
