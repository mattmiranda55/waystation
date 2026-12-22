<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime } from '@/lib/format';

interface Dashboard {
    id: number;
    name: string;
    widgets_count: number;
    owner: { id: number; name: string };
    sharing: 'private' | 'team' | 'everyone';
    team: { id: number; name: string } | null;
    updated_at: string;
}

defineProps<{
    mine: Dashboard[];
    shared: Dashboard[];
}>();

const confirm = useConfirm();

const right = { class: { th: 'text-right', td: 'text-right' } };

const mineColumns: TableColumn<Dashboard>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'sharing', header: 'Shared with' },
    { accessorKey: 'widgets_count', header: 'Widgets', meta: right },
    { accessorKey: 'updated_at', header: 'Updated' },
    { id: 'actions' },
];

const sharedColumns: TableColumn<Dashboard>[] = [
    { accessorKey: 'name', header: 'Name' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'sharing', header: 'Shared with' },
    { accessorKey: 'widgets_count', header: 'Widgets', meta: right },
    { accessorKey: 'updated_at', header: 'Updated' },
    { id: 'actions' },
];

function sharedWith(dashboard: Dashboard) {
    if (dashboard.sharing === 'everyone') {
        return 'Everyone';
    }
    if (dashboard.sharing === 'team' && dashboard.team) {
        return dashboard.team.name;
    }

    return null;
}

function duplicate(dashboard: Dashboard) {
    router.post(`/dashboards/${dashboard.id}/copies`);
}

async function destroy(dashboard: Dashboard) {
    const ok = await confirm({
        title: `Delete ${dashboard.name}?`,
        description:
            dashboard.sharing === 'private'
                ? "The dashboard and its widgets are removed. This can't be undone."
                : "Everyone it's shared with loses access. This can't be undone.",
        confirmLabel: 'Delete dashboard',
        color: 'error',
    });
    if (ok) {
        router.delete(`/dashboards/${dashboard.id}`, { preserveScroll: true });
    }
}

function mineActions(dashboard: Dashboard): DropdownMenuItem[] {
    return [
        { label: 'Open', icon: 'i-lucide-layout-dashboard', to: `/dashboards/${dashboard.id}` },
        { label: 'Rename', icon: 'i-lucide-pencil', onSelect: () => openRename(dashboard) },
        { label: 'Duplicate', icon: 'i-lucide-copy', onSelect: () => duplicate(dashboard) },
        { label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => destroy(dashboard) },
    ];
}

function sharedActions(dashboard: Dashboard): DropdownMenuItem[] {
    return [
        { label: 'Open', icon: 'i-lucide-layout-dashboard', to: `/dashboards/${dashboard.id}` },
        { label: 'Duplicate to my dashboards', icon: 'i-lucide-copy', onSelect: () => duplicate(dashboard) },
    ];
}

const renaming = ref<Dashboard | null>(null);
const renameTo = ref('');
const savingName = ref(false);
const renameError = ref('');

function openRename(dashboard: Dashboard) {
    renaming.value = dashboard;
    renameTo.value = dashboard.name;
    renameError.value = '';
}

function rename() {
    if (!renaming.value) {
        return;
    }
    router.patch(
        `/dashboards/${renaming.value.id}`,
        { name: renameTo.value.trim() },
        {
            preserveScroll: true,
            onStart: () => (savingName.value = true),
            onFinish: () => (savingName.value = false),
            onError: (errors) => (renameError.value = errors.name),
            onSuccess: () => (renaming.value = null),
        },
    );
}

const createOpen = ref(false);
const newName = ref('');
const creating = ref(false);
const createError = ref('');

function validateCreate() {
    return newName.value.trim() ? [] : [{ name: 'name', message: 'Enter a name for the dashboard.' }];
}

function create() {
    router.post(
        '/dashboards',
        { name: newName.value.trim() },
        {
            onStart: () => (creating.value = true),
            onError: (errors) => (createError.value = errors.name),
            onFinish: () => (creating.value = false),
        },
    );
}
</script>

<template>
    <Head title="Dashboards" />

    <PageHeader title="Dashboards">
        <template #actions>
            <UButton label="New dashboard" icon="i-lucide-plus" @click="createOpen = true" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <h2 class="font-semibold text-highlighted">My dashboards</h2>
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="mine" :columns="mineColumns" :ui="{ td: 'py-2.5' }">
                <template #name-cell="{ row }">
                    <Link :href="`/dashboards/${row.original.id}`" class="font-medium text-highlighted hover:underline">
                        {{ row.original.name }}
                    </Link>
                </template>
                <template #sharing-cell="{ row }">
                    <StatusBadge v-if="sharedWith(row.original)" tone="info">{{
                        sharedWith(row.original)
                    }}</StatusBadge>
                    <span v-else class="text-muted">Only me</span>
                </template>
                <template #widgets_count-cell="{ row }">
                    <span class="tabular-nums">{{ row.original.widgets_count }}</span>
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.updated_at) }}</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu :items="mineActions(row.original)" :content="{ align: 'end' }">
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
                    <div class="flex flex-col items-center gap-3 py-6">
                        <p class="text-sm text-muted">
                            You have no dashboards yet. Create one, or add a chart to one from Analytics.
                        </p>
                        <UButton label="New dashboard" icon="i-lucide-plus" size="sm" @click="createOpen = true" />
                    </div>
                </template>
            </UTable>
        </div>
    </section>

    <section class="flex flex-col gap-3">
        <h2 class="font-semibold text-highlighted">Shared with me</h2>
        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable :data="shared" :columns="sharedColumns" :ui="{ td: 'py-2.5' }">
                <template #name-cell="{ row }">
                    <Link :href="`/dashboards/${row.original.id}`" class="font-medium text-highlighted hover:underline">
                        {{ row.original.name }}
                    </Link>
                </template>
                <template #owner-cell="{ row }">{{ row.original.owner.name }}</template>
                <template #sharing-cell="{ row }">
                    <StatusBadge v-if="sharedWith(row.original)" tone="info">{{
                        sharedWith(row.original)
                    }}</StatusBadge>
                </template>
                <template #widgets_count-cell="{ row }">
                    <span class="tabular-nums">{{ row.original.widgets_count }}</span>
                </template>
                <template #updated_at-cell="{ row }">
                    <span class="text-muted tabular-nums">{{ formatDateTime(row.original.updated_at) }}</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UDropdownMenu :items="sharedActions(row.original)" :content="{ align: 'end' }">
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
                    <p class="py-6 text-sm text-muted">No one has shared a dashboard with you yet.</p>
                </template>
            </UTable>
        </div>
    </section>

    <UModal v-model:open="createOpen" title="New dashboard" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm id="create-dashboard" :state="{ name: newName }" :validate="validateCreate" @submit="create">
                <UFormField label="Name" name="name" :error="createError || undefined">
                    <UInput v-model="newName" name="name" autocomplete="off" class="w-full" autofocus />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="createOpen = false" />
            <UButton type="submit" form="create-dashboard" label="Create dashboard" :loading="creating" />
        </template>
    </UModal>

    <UModal
        :open="renaming !== null"
        title="Rename dashboard"
        :ui="{ footer: 'justify-end' }"
        @update:open="(open: boolean) => !open && (renaming = null)"
    >
        <template #body>
            <form id="rename-dashboard" @submit.prevent="rename">
                <UFormField label="Name" :error="renameError || undefined">
                    <UInput v-model="renameTo" class="w-full" autofocus maxlength="255" />
                </UFormField>
            </form>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="renaming = null" />
            <UButton
                type="submit"
                form="rename-dashboard"
                label="Save name"
                :loading="savingName"
                :disabled="!renameTo.trim()"
            />
        </template>
    </UModal>
</template>
