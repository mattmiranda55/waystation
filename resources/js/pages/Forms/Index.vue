<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SortHeader from '@/components/SortHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useCanManageMarketing } from '@/lib/roles';

interface SignupForm {
    id: number;
    name: string;
    status: 'active' | 'paused';
    submissions_30d: number;
    submissions_total: number;
    list: { id: number; name: string } | null;
    last_submission_at: string | null;
    created_by: { id: number; name: string };
}

const props = defineProps<{ forms: SignupForm[] }>();

const canManage = useCanManageMarketing();
const creating = ref(false);

function createForm() {
    router.post('/forms', {}, { onStart: () => (creating.value = true), onFinish: () => (creating.value = false) });
}

const tab = ref('all');
const sorting = ref([{ id: 'submissions_30d', desc: true }]);

const tabs = computed(() => [
    { label: 'All', value: 'all', badge: props.forms.length },
    { label: 'Active', value: 'active', badge: props.forms.filter((form) => form.status === 'active').length },
    { label: 'Paused', value: 'paused', badge: props.forms.filter((form) => form.status === 'paused').length },
]);

const rows = computed(() => props.forms.filter((form) => tab.value === 'all' || form.status === tab.value));

const right = { class: { th: 'text-right', td: 'text-right' } };

const columns: TableColumn<SignupForm>[] = [
    { accessorKey: 'name', header: 'Form' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'submissions_30d', header: '30 days', meta: right },
    { accessorKey: 'submissions_total', header: 'Total', meta: right },
    { id: 'list', header: 'Adds to list' },
    { accessorKey: 'last_submission_at', header: 'Last submission' },
];
</script>

<template>
    <Head title="Forms" />

    <PageHeader title="Forms" :description="plural(forms.length, 'form')">
        <template #actions>
            <UButton v-if="canManage" label="New form" icon="i-lucide-plus" :loading="creating" @click="createForm" />
        </template>
    </PageHeader>

    <section class="flex flex-col gap-3">
        <UTabs v-model="tab" :items="tabs" :content="false" variant="pill" size="sm" />

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable v-model:sorting="sorting" :data="rows" :columns="columns">
                <template #name-header="{ column }"><SortHeader :column="column" label="Form" /></template>
                <template #submissions_30d-header="{ column }">
                    <SortHeader :column="column" label="30 days" />
                </template>
                <template #submissions_total-header="{ column }">
                    <SortHeader :column="column" label="Total" />
                </template>
                <template #last_submission_at-header="{ column }">
                    <SortHeader :column="column" label="Last submission" />
                </template>

                <template #name-cell="{ row }">
                    <Link :href="`/forms/${row.original.id}`" class="font-medium text-highlighted hover:underline">
                        {{ row.original.name }}
                    </Link>
                    <p class="text-xs text-muted">Created by {{ row.original.created_by.name }}</p>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="row.original.status === 'active' ? 'ok' : 'warn'">
                        {{ row.original.status === 'active' ? 'Active' : 'Paused' }}
                    </StatusBadge>
                </template>
                <template #submissions_30d-cell="{ row }">
                    <span class="text-highlighted tabular-nums">{{ formatNumber(row.original.submissions_30d) }}</span>
                </template>
                <template #submissions_total-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.submissions_total) }}</span>
                </template>
                <template #list-cell="{ row }">
                    <Link
                        v-if="row.original.list"
                        :href="`/lists/${row.original.list.id}`"
                        class="text-highlighted hover:underline"
                    >
                        {{ row.original.list.name }}
                    </Link>
                    <span v-else class="text-muted">None</span>
                </template>
                <template #last_submission_at-cell="{ row }">
                    <time
                        v-if="row.original.last_submission_at"
                        :datetime="row.original.last_submission_at"
                        class="text-muted tabular-nums"
                    >
                        {{ formatDateTime(row.original.last_submission_at) }}
                    </time>
                    <span v-else class="text-muted">No submissions yet</span>
                </template>

                <template #empty>
                    <div v-if="tab !== 'all'" class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No {{ tab }} forms.</p>
                        <UButton
                            label="Show all forms"
                            color="neutral"
                            variant="outline"
                            size="sm"
                            @click="tab = 'all'"
                        />
                    </div>
                    <div v-else class="flex flex-col items-center gap-3">
                        <p class="text-sm text-muted">No forms yet. Create one to collect leads from your website.</p>
                        <UButton
                            v-if="canManage"
                            label="New form"
                            icon="i-lucide-plus"
                            size="sm"
                            :loading="creating"
                            @click="createForm"
                        />
                    </div>
                </template>
            </UTable>
        </div>
    </section>
</template>
