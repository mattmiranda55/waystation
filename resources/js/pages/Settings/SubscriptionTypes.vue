<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatNumber, formatPercent, plural, ratio } from '@/lib/format';

interface SubscriptionType {
    id: number;
    name: string;
    description: string | null;
    subscribed_count: number;
    opted_out_count: number;
    broadcast_count: number;
    last_sent_at: string | null;
    created_at: string;
}

defineProps<{ subscriptionTypes: SubscriptionType[]; unsubscribedFromAll: number }>();

const columns: TableColumn<SubscriptionType>[] = [
    { accessorKey: 'name', header: 'Type' },
    { accessorKey: 'subscribed_count', header: 'Eligible' },
    { accessorKey: 'opted_out_count', header: 'Opted out' },
    { id: 'opt_out_rate', header: 'Opt-out rate' },
    { accessorKey: 'broadcast_count', header: 'Broadcasts' },
    { accessorKey: 'last_sent_at', header: 'Last sent' },
    { id: 'actions', header: '' },
];

const confirm = useConfirm();

const formOpen = ref(false);
const saving = ref(false);
const editing = ref<SubscriptionType | null>(null);
const form = ref({ name: '', description: '' });
const errors = ref<Record<string, string>>({});

function openForm(type: SubscriptionType | null) {
    editing.value = type;
    form.value = type ? { name: type.name, description: type.description || '' } : { name: '', description: '' };
    errors.value = {};
    formOpen.value = true;
}

function validate(state: { name: string }): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Enter a name contacts will recognize.' }];
}

function save() {
    const data = { name: form.value.name, description: form.value.description || null };
    const options = {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => (formOpen.value = false),
        onError: (fields: Record<string, string>) => (errors.value = fields),
    };

    if (editing.value) {
        router.patch(`/settings/subscription-types/${editing.value.id}`, data, options);
    } else {
        router.post('/settings/subscription-types', data, options);
    }
}

async function destroy(type: SubscriptionType) {
    const confirmed = await confirm({
        title: `Delete ${type.name}?`,
        description: "Contacts' choices for it are deleted too. This can't be undone.",
        confirmLabel: 'Delete type',
    });
    if (confirmed) {
        router.delete(`/settings/subscription-types/${type.id}`, { preserveScroll: true });
    }
}

function optOutRate(type: SubscriptionType) {
    return ratio(type.opted_out_count, type.subscribed_count + type.opted_out_count);
}
</script>

<template>
    <Head title="Subscription types" />

    <SettingsLayout>
        <div>
            <SettingsSection :title="plural(subscriptionTypes.length, 'subscription type')" stacked>
                <template #actions>
                    <UButton
                        label="Preview preference center"
                        icon="i-lucide-eye"
                        color="neutral"
                        variant="outline"
                        to="/preferences/preview"
                    />
                    <UButton label="New type" icon="i-lucide-plus" @click="openForm(null)" />
                </template>

                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="subscriptionTypes" :columns="columns">
                        <template #name-cell="{ row }">
                            <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                            <p class="max-w-md truncate text-xs text-muted">{{ row.original.description }}</p>
                        </template>
                        <template #subscribed_count-cell="{ row }">
                            <span class="text-highlighted tabular-nums">
                                {{ formatNumber(row.original.subscribed_count) }}
                            </span>
                        </template>
                        <template #opted_out_count-cell="{ row }">
                            <span class="tabular-nums">{{ formatNumber(row.original.opted_out_count) }}</span>
                        </template>
                        <template #opt_out_rate-cell="{ row }">
                            <div v-if="optOutRate(row.original) !== null" class="flex items-center gap-2">
                                <UProgress
                                    :model-value="(optOutRate(row.original) as number) * 100"
                                    size="xs"
                                    color="neutral"
                                    class="w-20"
                                    :aria-label="`${formatPercent(optOutRate(row.original) as number)} opted out`"
                                />
                                <span class="text-muted tabular-nums">
                                    {{ formatPercent(optOutRate(row.original) as number) }}
                                </span>
                            </div>
                            <span v-else class="text-muted">No data yet</span>
                        </template>
                        <template #broadcast_count-cell="{ row }">
                            <span class="tabular-nums">{{ formatNumber(row.original.broadcast_count) }}</span>
                        </template>
                        <template #last_sent_at-cell="{ row }">
                            <span v-if="row.original.last_sent_at" class="text-muted">
                                {{ formatDate(row.original.last_sent_at) }}
                            </span>
                            <span v-else class="text-muted">Never</span>
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end">
                                <UButton
                                    label="Edit"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Edit ${row.original.name}`"
                                    @click="openForm(row.original)"
                                />
                                <UButton
                                    label="Delete"
                                    color="error"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Delete ${row.original.name}`"
                                    @click="destroy(row.original)"
                                />
                            </div>
                        </template>
                        <template #empty>
                            <div class="flex flex-col items-center gap-3 text-sm text-muted">
                                <p>No subscription types yet. Create one so contacts can choose what they get.</p>
                                <UButton label="New type" icon="i-lucide-plus" @click="openForm(null)" />
                            </div>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>

            <SettingsSection title="Unsubscribe from all" stacked>
                <UAlert
                    icon="i-lucide-shield-ban"
                    color="neutral"
                    variant="subtle"
                    :description="`${plural(unsubscribedFromAll, 'contact')} unsubscribed from everything. They're on the suppression list and get no broadcast or sequence email.`"
                    :actions="[
                        {
                            label: 'View suppressions',
                            to: '/suppressions?reasons[]=unsubscribe',
                            color: 'neutral',
                            variant: 'outline',
                            size: 'xs',
                        },
                    ]"
                />
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="formOpen"
        :title="editing ? `Edit ${editing.name}` : 'New subscription type'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm id="type-form" :state="form" :validate="validate" class="flex flex-col gap-4" @submit="save">
                <UFormField label="Name" name="name" required :error="errors.name">
                    <UInput v-model="form.name" placeholder="Customer stories" class="w-full" autocomplete="off" />
                </UFormField>
                <UFormField label="Description" name="description" :error="errors.description">
                    <UTextarea v-model="form.description" :rows="3" class="w-full" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="formOpen = false" />
            <UButton type="submit" form="type-form" :label="editing ? 'Save type' : 'Create type'" :loading="saving" />
        </template>
    </UModal>
</template>
