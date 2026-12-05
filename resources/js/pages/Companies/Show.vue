<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatDateTime, formatNumber, lifecycleStages } from '@/lib/format';
import type { LifecycleStage } from '@/types';

interface CompanyContact {
    id: number;
    name: string;
    email: string;
    lifecycle_stage: LifecycleStage;
    owner: { id: number; name: string } | null;
    last_activity_at: string;
    suppressed: boolean;
}

defineProps<{
    company: {
        id: number;
        name: string;
        domain: string;
        owner: { id: number; name: string } | null;
        created_at: string;
        contacts_count: number;
        custom: Record<string, string>;
    };
    stageCounts: { stage: LifecycleStage; count: number }[];
    contacts: CompanyContact[];
    activity: { id: number; contact: { id: number; name: string }; title: string; at: string }[];
}>();

const columns: TableColumn<CompanyContact>[] = [
    { accessorKey: 'name', header: 'Name' },
    { accessorKey: 'lifecycle_stage', header: 'Lifecycle stage' },
    { id: 'owner', header: 'Owner' },
    { accessorKey: 'last_activity_at', header: 'Last activity' },
];
</script>

<template>
    <Head :title="company.name" />

    <PageHeader :title="company.name" :back="{ href: '/companies', label: 'Companies' }">
        <template #meta>
            <p class="mt-1 flex items-center gap-2 text-sm text-muted">
                <UIcon name="i-lucide-globe" class="size-4" />
                <span class="font-mono">{{ company.domain }}</span>
            </p>
        </template>
        <template #actions>
            <UButton label="Edit company" icon="i-lucide-pencil" color="neutral" variant="outline" />
            <UButton label="Add contact" icon="i-lucide-user-plus" />
        </template>
    </PageHeader>

    <div class="grid gap-6 lg:grid-cols-[320px_1fr]">
        <aside class="flex flex-col gap-4">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Details</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Domain</dt>
                        <dd class="font-mono text-xs leading-5">{{ company.domain }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Owner</dt>
                        <dd>{{ company.owner ? company.owner.name : 'Unassigned' }}</dd>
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
                    <UTable
                        :data="contacts"
                        :columns="columns"
                        :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
                    >
                        <template #name-cell="{ row }">
                            <Link :href="`/contacts/${row.original.id}`" class="group block">
                                <span
                                    class="flex items-center gap-1.5 font-medium text-highlighted group-hover:underline"
                                >
                                    {{ row.original.name }}
                                    <UTooltip v-if="row.original.suppressed" text="Suppressed: no email is sent">
                                        <UIcon name="i-lucide-shield-ban" class="size-3.5 text-error" />
                                    </UTooltip>
                                </span>
                                <span class="block font-mono text-xs text-muted">{{ row.original.email }}</span>
                            </Link>
                        </template>
                        <template #lifecycle_stage-cell="{ row }">
                            <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                                {{ lifecycleStages[row.original.lifecycle_stage].label }}
                            </StatusBadge>
                        </template>
                        <template #owner-cell="{ row }">
                            <span v-if="row.original.owner">{{ row.original.owner.name }}</span>
                            <span v-else class="text-dimmed">Unassigned</span>
                        </template>
                        <template #last_activity_at-cell="{ row }">
                            <span class="text-muted tabular-nums">{{
                                formatDateTime(row.original.last_activity_at)
                            }}</span>
                        </template>
                    </UTable>
                </div>
            </div>

            <div class="flex flex-col gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Recent activity</h2>
                <ul class="divide-y divide-default rounded-md border border-default bg-default text-sm">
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
                            <span class="text-muted">: {{ item.title }}</span>
                        </span>
                        <time class="shrink-0 text-xs text-muted tabular-nums">{{ formatDateTime(item.at) }}</time>
                    </li>
                </ul>
            </div>
        </section>
    </div>
</template>
