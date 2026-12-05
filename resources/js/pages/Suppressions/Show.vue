<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, suppressionReasons } from '@/lib/format';
import type { SuppressionReason } from '@/types';

interface Trigger {
    type: 'campaign' | 'sequence';
    id: number;
    name: string;
}

interface HistoryEntry {
    id: number;
    action: 'added' | 'removed';
    reason: SuppressionReason;
    source: string;
    user: { id: number; name: string } | null;
    note: string | null;
    trigger: Trigger | null;
    webhooks_sent: number;
    at: string;
}

const props = defineProps<{
    canRemove: boolean;
    suppression: {
        id: number;
        email: string;
        domain: string;
        reason: SuppressionReason;
        source: string;
        suppressed_at: string;
        contact: { id: number; name: string; company: { id: number; name: string } | null } | null;
        trigger: Trigger | null;
        detail: string;
    };
    history: HistoryEntry[];
    payload: Record<string, unknown>;
}>();

const payloadText = computed(() => JSON.stringify(props.payload, null, 2));

function triggerHref(trigger: Trigger) {
    return trigger.type === 'campaign' ? `/campaigns/${trigger.id}` : `/sequences/${trigger.id}`;
}

const removeOpen = ref(false);
const removeNote = ref('');
</script>

<template>
    <Head :title="suppression.email" />

    <PageHeader :title="suppression.email" :back="{ href: '/suppressions', label: 'Suppressions' }">
        <template #badges>
            <StatusBadge :tone="suppressionReasons[suppression.reason].tone">
                {{ suppressionReasons[suppression.reason].label }}
            </StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Suppressed since {{ formatDateTime(suppression.suppressed_at) }}. No campaign or sequence email is sent
                to this address.
            </p>
        </template>
        <template #actions>
            <UTooltip
                :text="canRemove ? 'Lets this address receive email again' : 'Only managers and admins can remove'"
            >
                <UButton
                    label="Remove from list"
                    icon="i-lucide-shield-off"
                    color="error"
                    variant="outline"
                    :disabled="!canRemove"
                    @click="removeOpen = true"
                />
            </UTooltip>
        </template>
    </PageHeader>

    <div class="grid gap-6 lg:grid-cols-3">
        <div class="flex flex-col gap-6 lg:col-span-2">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between">
                        <h2 class="font-semibold text-highlighted">History</h2>
                        <span class="text-xs text-muted">Every add and remove, kept permanently</span>
                    </div>
                </template>
                <ol class="divide-y divide-default">
                    <li v-for="entry in history" :key="entry.id" class="flex gap-4 px-5 py-4">
                        <span
                            class="mt-0.5 grid size-8 shrink-0 place-items-center rounded-full"
                            :class="entry.action === 'added' ? 'bg-error/10 text-error' : 'bg-success/10 text-success'"
                        >
                            <UIcon
                                :name="entry.action === 'added' ? 'i-lucide-shield-ban' : 'i-lucide-shield-check'"
                                class="size-4"
                            />
                        </span>
                        <div class="min-w-0 flex-1">
                            <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                                <p class="text-sm text-highlighted">
                                    <template v-if="entry.action === 'added'">
                                        Added as {{ suppressionReasons[entry.reason].label.toLowerCase() }} by
                                        <span class="font-medium">{{ entry.source }}</span>
                                    </template>
                                    <template v-else>
                                        Removed by <span class="font-medium">{{ entry.user?.name }}</span>
                                    </template>
                                </p>
                                <span class="text-xs text-muted tabular-nums">{{ formatDateTime(entry.at) }}</span>
                            </div>
                            <p v-if="entry.trigger" class="mt-1 text-sm text-muted">
                                From
                                <Link :href="triggerHref(entry.trigger)" class="text-primary hover:underline">
                                    {{ entry.trigger.name }}
                                </Link>
                            </p>
                            <blockquote
                                v-if="entry.note"
                                class="mt-2 rounded-md border-l-2 border-default bg-elevated/60 px-3 py-2 text-sm"
                            >
                                {{ entry.note }}
                            </blockquote>
                            <p class="mt-1.5 text-xs text-dimmed">
                                Sent to {{ entry.webhooks_sent }} outgoing webhooks as
                                <code class="font-mono">suppression.{{ entry.action }}</code>
                            </p>
                        </div>
                    </li>
                </ol>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between">
                        <div>
                            <h2 class="font-semibold text-highlighted">Provider payload</h2>
                            <p class="text-xs text-muted">Raw event from {{ suppression.source }}, as received</p>
                        </div>
                        <CopyTextButton :value="payloadText" label="Copy payload" />
                    </div>
                </template>
                <pre class="overflow-x-auto px-5 py-4 font-mono text-xs leading-relaxed text-toned">{{
                    payloadText
                }}</pre>
            </UCard>
        </div>

        <UCard class="self-start">
            <template #header>
                <h2 class="font-semibold text-highlighted">Details</h2>
            </template>
            <dl class="flex flex-col gap-4 text-sm">
                <div>
                    <dt class="text-muted">Reason</dt>
                    <dd class="mt-0.5 text-highlighted">{{ suppressionReasons[suppression.reason].label }}</dd>
                </div>
                <div>
                    <dt class="text-muted">Source</dt>
                    <dd class="mt-0.5 text-highlighted">{{ suppression.source }} (incoming webhook)</dd>
                </div>
                <div>
                    <dt class="text-muted">Domain</dt>
                    <dd class="mt-0.5">
                        <Link
                            :href="`/suppressions?search=${suppression.domain}`"
                            class="font-mono text-primary hover:underline"
                        >
                            {{ suppression.domain }}
                        </Link>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Contact</dt>
                    <dd class="mt-0.5">
                        <template v-if="suppression.contact">
                            <Link :href="`/contacts/${suppression.contact.id}`" class="text-primary hover:underline">
                                {{ suppression.contact.name }}
                            </Link>
                            <span v-if="suppression.contact.company" class="text-muted">
                                at
                                <Link :href="`/companies/${suppression.contact.company.id}`" class="hover:underline">
                                    {{ suppression.contact.company.name }}
                                </Link>
                            </span>
                        </template>
                        <span v-else class="text-dimmed">No contact with this email</span>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Triggered by</dt>
                    <dd class="mt-0.5">
                        <Link
                            v-if="suppression.trigger"
                            :href="triggerHref(suppression.trigger)"
                            class="text-primary hover:underline"
                        >
                            {{ suppression.trigger.name }}
                        </Link>
                        <span v-else class="text-dimmed">None</span>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Bounce detail</dt>
                    <dd class="mt-0.5 font-mono text-xs leading-relaxed text-highlighted">{{ suppression.detail }}</dd>
                </div>
            </dl>
        </UCard>
    </div>

    <UModal v-model:open="removeOpen" title="Remove from suppression list">
        <template #body>
            <div class="flex flex-col gap-4">
                <p class="text-sm">
                    <span class="font-mono">{{ suppression.email }}</span> will be able to receive email again. The
                    removal and your note are kept in this address's history and sent to outgoing webhooks as
                    suppression.removed.
                </p>
                <UAlert
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="This address hard bounced"
                    description="Sending to a mailbox that does not exist hurts your sender reputation. Remove it only if you know the mailbox works again."
                />
                <UFormField label="Note" required>
                    <UTextarea v-model="removeNote" :rows="3" placeholder="Why this is being removed" class="w-full" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="removeOpen = false" />
                <UButton
                    label="Remove from list"
                    color="error"
                    :disabled="!removeNote.trim()"
                    @click="removeOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
