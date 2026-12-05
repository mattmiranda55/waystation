<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import { formatDate, formatNumber, formatPercent } from '@/lib/format';

interface SubscriptionType {
    id: number;
    name: string;
    description: string;
    subscribed_count: number;
    opted_out_count: number;
    campaign_count: number;
    last_sent_at: string | null;
    created_at: string;
}

defineProps<{ subscriptionTypes: SubscriptionType[]; unsubscribedFromAll: number }>();

const columns: TableColumn<SubscriptionType>[] = [
    { accessorKey: 'name', header: 'Type' },
    { accessorKey: 'subscribed_count', header: 'Subscribed' },
    { accessorKey: 'opted_out_count', header: 'Opted out' },
    { id: 'opt_out_rate', header: 'Opt-out rate' },
    { accessorKey: 'campaign_count', header: 'Campaigns' },
    { accessorKey: 'last_sent_at', header: 'Last sent' },
    { id: 'actions', header: '' },
];

const formOpen = ref(false);
const editing = ref<SubscriptionType | null>(null);
const formName = ref('');
const formDescription = ref('');

function openForm(type: SubscriptionType | null) {
    editing.value = type;
    formName.value = type ? type.name : '';
    formDescription.value = type ? type.description : '';
    formOpen.value = true;
}

function optOutRate(type: SubscriptionType) {
    return type.opted_out_count / (type.subscribed_count + type.opted_out_count);
}
</script>

<template>
    <Head title="Subscription types" />

    <SettingsLayout>
        <template #actions>
            <UButton
                label="Preview preference center"
                icon="i-lucide-external-link"
                color="neutral"
                variant="outline"
                to="/preferences/preview"
            />
            <UButton label="New type" icon="i-lucide-plus" @click="openForm(null)" />
        </template>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="subscriptionTypes"
                :columns="columns"
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-cell="{ row }">
                    <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                    <p class="max-w-md truncate text-xs text-muted">{{ row.original.description }}</p>
                </template>
                <template #subscribed_count-cell="{ row }">
                    <span class="text-highlighted tabular-nums">{{ formatNumber(row.original.subscribed_count) }}</span>
                </template>
                <template #opted_out_count-cell="{ row }">
                    <span class="tabular-nums">{{ formatNumber(row.original.opted_out_count) }}</span>
                </template>
                <template #opt_out_rate-cell="{ row }">
                    <div class="flex items-center gap-2">
                        <UProgress
                            :model-value="optOutRate(row.original) * 100"
                            size="xs"
                            color="neutral"
                            class="w-20"
                        />
                        <span class="text-muted tabular-nums">{{ formatPercent(optOutRate(row.original)) }}</span>
                    </div>
                </template>
                <template #campaign_count-cell="{ row }">
                    <Link href="/campaigns" class="text-primary tabular-nums hover:underline">
                        {{ row.original.campaign_count }}
                    </Link>
                </template>
                <template #last_sent_at-cell="{ row }">
                    <span v-if="row.original.last_sent_at" class="text-muted">{{
                        formatDate(row.original.last_sent_at)
                    }}</span>
                    <span v-else class="text-dimmed">Never</span>
                </template>
                <template #actions-cell="{ row }">
                    <div class="flex justify-end">
                        <UButton
                            label="Edit"
                            color="neutral"
                            variant="ghost"
                            size="sm"
                            @click="openForm(row.original)"
                        />
                    </div>
                </template>
            </UTable>
        </div>

        <UAlert
            icon="i-lucide-shield-ban"
            color="neutral"
            variant="subtle"
            title="Unsubscribe from all"
            :description="`${formatNumber(unsubscribedFromAll)} contacts are on the suppression list and get no campaign or sequence email.`"
            :actions="[
                { label: 'View suppressions', to: '/suppressions', color: 'neutral', variant: 'outline', size: 'xs' },
            ]"
        />
    </SettingsLayout>

    <UModal v-model:open="formOpen" :title="editing ? `Edit ${editing.name}` : 'New subscription type'">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Name" required help="Contacts see this name in the preference center.">
                    <UInput v-model="formName" placeholder="Customer stories" class="w-full" />
                </UFormField>
                <UFormField label="Description" help="One line on what this email is about and how often it goes out.">
                    <UTextarea v-model="formDescription" :rows="3" class="w-full" />
                </UFormField>
                <p v-if="editing" class="text-xs text-muted">
                    {{ formatNumber(editing.subscribed_count) }} contacts are subscribed. Renaming does not change who
                    is subscribed.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="formOpen = false" />
                <UButton
                    :label="editing ? 'Save type' : 'Create type'"
                    :disabled="!formName.trim()"
                    @click="formOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
