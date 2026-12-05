<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import SuppressedIcon from '@/components/SuppressedIcon.vue';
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
                <span class="font-mono" translate="no">{{ company.domain }}</span>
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
                            <time :datetime="row.original.last_activity_at" class="text-muted tabular-nums">
                                {{ formatDateTime(row.original.last_activity_at) }}
                            </time>
                        </template>
                        <template #empty>
                            <div class="flex flex-col items-center gap-3">
                                <p class="text-sm text-muted">
                                    No contacts at {{ company.name }} yet. Contacts with a {{ company.domain }} email
                                    join automatically.
                                </p>
                                <UButton label="Add contact" icon="i-lucide-user-plus" size="sm" />
                            </div>
                        </template>
                    </UTable>
                </div>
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
</template>
