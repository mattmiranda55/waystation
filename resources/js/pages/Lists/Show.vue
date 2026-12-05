<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import TablePagination from '@/components/TablePagination.vue';
import StatCard from '@/components/StatCard.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatDateTime, formatNumber, lifecycleStages } from '@/lib/format';
import type { LifecycleStage, Paginated } from '@/types';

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
    contact: { id: number; name: string; email: string };
    action: 'joined' | 'left';
    via: string;
    user: { id: number; name: string } | null;
    at: string;
}

const props = defineProps<{
    list: {
        id: number;
        name: string;
        description: string;
        member_count: number;
        owner: { id: number; name: string };
        created_at: string;
        used_by: { id: number; name: string; status: string }[];
    };
    stats: { joined_30d: number; left_30d: number; suppressed: number; growth: { label: string; count: number }[] };
    members: Paginated & { data: Member[] };
    history: MembershipEvent[];
}>();

const tab = ref('members');
const tabs = [
    { label: 'Members', value: 'members', icon: 'i-lucide-users' },
    { label: 'History', value: 'history', icon: 'i-lucide-history' },
];

const search = ref('');
const page = ref(props.members.page);
const perPage = ref(props.members.per_page);

watch([page, perPage], () => {
    router.get(
        `/lists/${props.list.id}`,
        { search: search.value, page: page.value, per_page: perPage.value },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});
const rowSelection = ref<Record<string, boolean>>({});
const selectedCount = computed(() => Object.values(rowSelection.value).filter(Boolean).length);

const counts = props.stats.growth.map((point) => point.count);
const peak = Math.max(...counts);
// Start the bars just under the smallest non-empty week so small changes on a large list stay visible...
const floor = Math.min(...counts.filter((count) => count > 0)) * 0.97;

function barHeight(count: number) {
    if (count === 0) {
        return 2;
    }

    return 8 + ((count - floor) / (peak - floor)) * 80;
}

const columns: TableColumn<Member>[] = [
    { id: 'select' },
    { accessorKey: 'name', header: 'Contact' },
    { accessorKey: 'company', header: 'Company' },
    { accessorKey: 'lifecycle_stage', header: 'Stage' },
    { accessorKey: 'joined_at', header: 'Joined list' },
];

const addOpen = ref(false);
const addEmails = ref('');
const addCount = computed(() => addEmails.value.split(/[\s,;]+/).filter((line) => line.includes('@')).length);
const removeOpen = ref(false);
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
                Owned by {{ list.owner.name }}. Created {{ formatDate(list.created_at) }}. Used by
                <template v-for="(campaign, index) in list.used_by" :key="campaign.id">
                    <Link :href="`/campaigns/${campaign.id}`" class="text-primary hover:underline">{{
                        campaign.name
                    }}</Link
                    ><span>{{ index < list.used_by.length - 1 ? ', ' : '.' }}</span>
                </template>
            </p>
        </template>
        <template #actions>
            <UButton label="Export CSV" icon="i-lucide-download" color="neutral" variant="outline" />
            <UButton label="Add contacts" icon="i-lucide-user-plus" @click="addOpen = true" />
        </template>
    </PageHeader>

    <section class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard label="Members" :value="formatNumber(list.member_count)" />
        <StatCard label="Joined, last 30 days" :value="`+${formatNumber(stats.joined_30d)}`" />
        <StatCard label="Left, last 30 days" :value="formatNumber(stats.left_30d)" />
        <StatCard
            label="Suppressed members"
            :value="formatNumber(stats.suppressed)"
            hint="Stay on the list but are skipped on every send"
        />
    </section>

    <section class="rounded-md border border-default bg-default p-4">
        <div class="mb-3 flex items-baseline justify-between">
            <h2 class="text-sm font-medium text-highlighted">List size over time</h2>
            <span class="text-xs text-muted">From membership history. Axis starts near the lowest week.</span>
        </div>
        <div class="flex h-28 items-end gap-2">
            <div v-for="point in stats.growth" :key="point.label" class="flex flex-1 flex-col items-center gap-1.5">
                <div
                    class="w-full rounded-sm bg-primary/70"
                    :style="{ height: `${barHeight(point.count)}px` }"
                    :title="`${point.label}: ${formatNumber(point.count)}`"
                />
                <span class="text-[11px] text-muted">{{ point.label }}</span>
            </div>
        </div>
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
            <UTabs v-model="tab" :items="tabs" :content="false" variant="link" size="sm" />
            <UInput
                v-if="tab === 'members'"
                v-model="search"
                icon="i-lucide-search"
                placeholder="Search members"
                class="w-full sm:w-64"
            />
        </div>

        <template v-if="tab === 'members'">
            <div
                v-if="selectedCount"
                class="flex items-center justify-between rounded-md border border-primary/25 bg-primary/10 px-4 py-1.5 text-sm text-primary"
            >
                <span>{{ selectedCount }} selected</span>
                <UButton
                    label="Remove from list"
                    icon="i-lucide-user-minus"
                    color="error"
                    variant="ghost"
                    size="sm"
                    @click="removeOpen = true"
                />
            </div>

            <div class="overflow-hidden rounded-md border border-default bg-default">
                <UTable
                    v-model:row-selection="rowSelection"
                    :data="members.data"
                    :columns="columns"
                    :ui="{ th: 'py-2 text-xs', td: 'py-2.5 whitespace-nowrap', thead: 'bg-elevated/60' }"
                >
                    <template #select-header="{ table }">
                        <UCheckbox
                            :model-value="
                                table.getIsSomePageRowsSelected() ? 'indeterminate' : table.getIsAllPageRowsSelected()
                            "
                            aria-label="Select all"
                            @update:model-value="(value) => table.toggleAllPageRowsSelected(!!value)"
                        />
                    </template>
                    <template #select-cell="{ row }">
                        <UCheckbox
                            :model-value="row.getIsSelected()"
                            aria-label="Select row"
                            @update:model-value="(value) => row.toggleSelected(!!value)"
                        />
                    </template>
                    <template #name-cell="{ row }">
                        <div class="flex items-center gap-2">
                            <Link
                                :href="`/contacts/${row.original.id}`"
                                class="font-medium text-highlighted hover:underline"
                            >
                                {{ row.original.name }}
                            </Link>
                            <UTooltip
                                v-if="row.original.suppressed"
                                text="Suppressed. Sends to this address are skipped."
                            >
                                <UIcon name="i-lucide-shield-ban" class="size-3.5 text-error" />
                            </UTooltip>
                        </div>
                        <div class="font-mono text-xs text-muted">{{ row.original.email }}</div>
                    </template>
                    <template #company-cell="{ row }">
                        <span v-if="row.original.company">{{ row.original.company }}</span>
                        <span v-else class="text-dimmed">None</span>
                    </template>
                    <template #lifecycle_stage-cell="{ row }">
                        <StatusBadge :tone="lifecycleStages[row.original.lifecycle_stage].tone">
                            {{ lifecycleStages[row.original.lifecycle_stage].label }}
                        </StatusBadge>
                    </template>
                    <template #joined_at-cell="{ row }">
                        <span class="text-muted tabular-nums">{{ formatDate(row.original.joined_at) }}</span>
                    </template>
                </UTable>
                <TablePagination v-model:page="page" v-model:per-page="perPage" :total="members.total" />
            </div>
        </template>

        <ol v-else class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
            <li v-for="event in history" :key="event.id" class="flex items-center gap-3 px-4 py-3 text-sm">
                <span
                    class="grid size-7 shrink-0 place-items-center rounded-full"
                    :class="event.action === 'joined' ? 'bg-success/10 text-success' : 'bg-error/10 text-error'"
                >
                    <UIcon
                        :name="event.action === 'joined' ? 'i-lucide-log-in' : 'i-lucide-log-out'"
                        class="size-3.5"
                    />
                </span>
                <div class="min-w-0 flex-1">
                    <Link :href="`/contacts/${event.contact.id}`" class="font-medium text-highlighted hover:underline">
                        {{ event.contact.name }}
                    </Link>
                    {{ event.action === 'joined' ? 'joined' : 'left' }}
                    <span class="text-muted">
                        · {{ event.via }}<template v-if="event.user"> by {{ event.user.name }}</template>
                    </span>
                    <div class="font-mono text-xs text-muted">{{ event.contact.email }}</div>
                </div>
                <span class="shrink-0 text-xs text-muted tabular-nums">{{ formatDateTime(event.at) }}</span>
            </li>
        </ol>
    </section>

    <UModal v-model:open="addOpen" title="Add contacts to this list">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField
                    label="Email addresses"
                    :hint="`${addCount} found`"
                    help="New addresses are created as contacts."
                >
                    <UTextarea
                        v-model="addEmails"
                        :rows="6"
                        placeholder="One per line, or separated by commas"
                        class="w-full"
                        :ui="{ base: 'font-mono text-sm' }"
                    />
                </UFormField>
                <UButton
                    label="Upload a CSV instead"
                    icon="i-lucide-file-up"
                    color="neutral"
                    variant="link"
                    class="self-start px-0"
                />
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
                <UButton :label="`Add ${addCount} contacts`" :disabled="addCount === 0" @click="addOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="removeOpen" title="Remove from list">
        <template #body>
            <p class="text-sm">
                {{ selectedCount }} contacts will leave {{ list.name }}. The contacts stay in Waystation, and the
                removal is kept in the list history.
            </p>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="removeOpen = false" />
                <UButton :label="`Remove ${selectedCount} contacts`" color="error" @click="removeOpen = false" />
            </div>
        </template>
    </UModal>
</template>
