<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, plural, suppressionReasons } from '@/lib/format';
import type { SuppressionReason } from '@/types';

type SourceType = 'webhook' | 'delivery' | 'unsubscribe' | 'import' | 'manual';

interface Trigger {
    type: 'broadcast' | 'sequence';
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
        source_type: SourceType;
        suppressed_at: string;
        contact: { id: number; name: string; company: { id: number; name: string } | null } | null;
        trigger: Trigger | null;
        detail: string | null;
    };
    history: HistoryEntry[];
    payload: Record<string, unknown>;
}>();

const sourceTypes: Record<SourceType, string> = {
    webhook: 'Incoming webhook',
    delivery: 'Delivery report',
    unsubscribe: 'Unsubscribe link',
    import: 'Import',
    manual: 'Added by hand',
};

const detailLabels: Record<SuppressionReason, string> = {
    hard_bounce: 'Bounce detail',
    complaint: 'Complaint detail',
    unsubscribe: 'Unsubscribe detail',
    manual: 'Note',
};

const sourceTypeLabel = computed(() => sourceTypes[props.suppression.source_type]);
const hasPayload = computed(() => Object.keys(props.payload).length > 0);
const payloadText = computed(() => JSON.stringify(props.payload, null, 2));

function triggerHref(trigger: Trigger) {
    return trigger.type === 'broadcast' ? `/broadcasts/${trigger.id}` : `/sequences/${trigger.id}`;
}

function triggerIcon(trigger: Trigger) {
    return trigger.type === 'broadcast' ? 'i-lucide-send' : 'i-lucide-route';
}

const removeOpen = ref(false);
const removing = ref(false);
const removal = ref({ note: '' });

function validateRemoval(state: typeof removal.value): FormError[] {
    return state.note.trim() ? [] : [{ name: 'note', message: 'Add a note so others know why it was removed.' }];
}

function remove() {
    router.delete(`/suppressions/${props.suppression.id}`, {
        data: removal.value,
        onStart: () => (removing.value = true),
        onFinish: () => (removing.value = false),
    });
}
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
                Suppressed since
                <time :datetime="suppression.suppressed_at">{{ formatDateTime(suppression.suppressed_at) }}</time>.
            </p>
        </template>
        <template #actions>
            <UButton
                v-if="canRemove"
                label="Remove from list"
                icon="i-lucide-shield-off"
                color="error"
                variant="outline"
                @click="removeOpen = true"
            />
            <p v-else class="flex items-center gap-1.5 text-sm text-muted">
                <UIcon name="i-lucide-lock" class="size-4" />
                Only admins, managers and marketing can remove addresses.
            </p>
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div class="flex flex-col gap-6 lg:col-span-2">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">History</h2>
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
                                        <span class="font-medium">{{
                                            entry.user ? entry.user.name : entry.source
                                        }}</span>
                                    </template>
                                    <template v-else>
                                        Removed by
                                        <span class="font-medium">{{
                                            entry.user ? entry.user.name : entry.source
                                        }}</span>
                                    </template>
                                </p>
                                <time :datetime="entry.at" class="text-xs text-muted tabular-nums">
                                    {{ formatDateTime(entry.at) }}
                                </time>
                            </div>
                            <p v-if="entry.trigger" class="mt-1 flex items-center gap-1.5 text-sm text-muted">
                                From
                                <UIcon :name="triggerIcon(entry.trigger)" class="size-3.5" />
                                <Link :href="triggerHref(entry.trigger)" class="text-primary hover:underline">
                                    {{ entry.trigger.name }}
                                </Link>
                            </p>
                            <blockquote
                                v-if="entry.note"
                                class="mt-2 rounded-md border-l-2 border-default bg-elevated/60 px-3 py-2 text-sm break-words"
                            >
                                {{ entry.note }}
                            </blockquote>
                            <p v-if="entry.webhooks_sent > 0" class="mt-1.5 text-xs text-muted">
                                Sent to {{ plural(entry.webhooks_sent, 'outgoing webhook') }}
                            </p>
                        </div>
                    </li>
                </ol>
            </UCard>

            <UCard v-if="hasPayload" :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between">
                        <h2 class="text-sm font-semibold text-highlighted">Event from {{ suppression.source }}</h2>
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
                <h2 class="text-sm font-semibold text-highlighted">Details</h2>
            </template>
            <dl class="flex flex-col gap-4 text-sm">
                <div>
                    <dt class="text-muted">Reason</dt>
                    <dd class="mt-0.5 text-highlighted">{{ suppressionReasons[suppression.reason].label }}</dd>
                </div>
                <div>
                    <dt class="text-muted">Source</dt>
                    <dd class="mt-0.5 text-highlighted">
                        {{ suppression.source }}
                        <span v-if="sourceTypeLabel !== suppression.source" class="text-muted">
                            ({{ sourceTypeLabel.toLowerCase() }})
                        </span>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Domain</dt>
                    <dd class="mt-0.5">
                        <Link
                            :href="`/suppressions?search=${encodeURIComponent(suppression.domain)}`"
                            class="font-mono text-primary hover:underline"
                            translate="no"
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
                        <span v-else class="text-muted">No contact with this email</span>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">Triggered by</dt>
                    <dd class="mt-0.5">
                        <span v-if="suppression.trigger" class="flex items-center gap-1.5">
                            <UIcon :name="triggerIcon(suppression.trigger)" class="size-3.5 text-muted" />
                            <Link :href="triggerHref(suppression.trigger)" class="text-primary hover:underline">
                                {{ suppression.trigger.name }}
                            </Link>
                        </span>
                        <span v-else class="text-muted">None</span>
                    </dd>
                </div>
                <div v-if="suppression.detail">
                    <dt class="text-muted">{{ detailLabels[suppression.reason] }}</dt>
                    <dd
                        class="mt-0.5 text-xs leading-relaxed break-words text-highlighted"
                        :class="{ 'font-mono': suppression.reason === 'hard_bounce' }"
                    >
                        {{ suppression.detail }}
                    </dd>
                </div>
            </dl>
        </UCard>
    </div>

    <UModal v-model:open="removeOpen" title="Remove from suppression list" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="remove-suppression"
                :state="removal"
                :validate="validateRemoval"
                class="flex flex-col gap-4"
                @submit="remove"
            >
                <p class="text-sm">
                    <span class="font-mono" translate="no">{{ suppression.email }}</span> will be able to receive email
                    again. Your note is kept in this address's history.
                </p>
                <UAlert
                    v-if="suppression.reason === 'hard_bounce'"
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="This address hard bounced"
                    description="Sending to a mailbox that does not exist hurts your sender reputation. Remove it only if you know the mailbox works again."
                />
                <UAlert
                    v-else-if="suppression.reason === 'complaint'"
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="This person marked your email as spam"
                    description="More complaints from this address can get your domain blocked. Remove it only if they asked to hear from you again."
                />
                <UFormField label="Note" name="note" required>
                    <UTextarea
                        v-model="removal.note"
                        name="note"
                        :rows="3"
                        placeholder="Why this is being removed…"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="removeOpen = false" />
            <UButton
                type="submit"
                form="remove-suppression"
                label="Remove from list"
                color="error"
                :loading="removing"
            />
        </template>
    </UModal>
</template>
