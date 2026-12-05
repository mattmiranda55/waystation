<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber } from '@/lib/format';

interface Source {
    id: number;
    name: string;
    url: string;
    secret: string;
    sender_key: string | null;
    active: boolean;
    last_received_at: string | null;
    events_received: number;
    suppressions_added: number;
}

interface Endpoint {
    id: number;
    name: string;
    url: string;
    events: string[];
    active: boolean;
    last_delivery: { status: number; at: string } | null;
    failed_24h: number;
}

const props = defineProps<{
    sources: Source[];
    endpoints: Endpoint[];
    events: { value: string; description: string }[];
    newSource: { url: string; secret: string };
}>();

const revealedSecrets = ref<number[]>([]);
const revealedKeys = ref<number[]>([]);
const senderKeys = ref(
    Object.fromEntries(props.sources.map((source) => [source.id, source.sender_key ? source.sender_key : ''])),
);

function masked(secret: string) {
    return `${'•'.repeat(20)}${secret.slice(-4)}`;
}

function toggle(list: number[], id: number) {
    return list.includes(id) ? list.filter((item) => item !== id) : [...list, id];
}

const sourceOpen = ref(false);
const sourceCreated = ref(false);
const sourceName = ref('');

function openSource() {
    sourceName.value = '';
    sourceCreated.value = false;
    sourceOpen.value = true;
}

const endpointOpen = ref(false);
const newEndpoint = ref({ name: '', url: '', events: props.events.map((event) => event.value) });
const eventOptions = props.events.map((event) => ({
    value: event.value,
    label: event.value,
    description: event.description,
}));
</script>

<template>
    <Head title="Webhooks" />

    <SettingsLayout>
        <div>
            <SettingsSection
                title="Incoming sources"
                description="Other systems that send email report bounces, complaints and unsubscribes here. Incoming events only add suppressions. They never remove one."
            >
                <template #aside>
                    <UButton
                        label="Add source"
                        icon="i-lucide-plus"
                        color="neutral"
                        variant="outline"
                        @click="openSource"
                    />
                </template>

                <div class="grid gap-4 xl:grid-cols-2">
                    <UCard v-for="source in sources" :key="source.id" :ui="{ body: 'flex flex-col gap-4' }">
                        <div class="flex items-start justify-between gap-3">
                            <div class="flex items-center gap-3">
                                <span class="grid size-9 place-items-center rounded-md bg-primary/10 text-primary">
                                    <UIcon name="i-lucide-arrow-down-to-line" class="size-5" />
                                </span>
                                <h3 class="font-semibold text-highlighted">{{ source.name }}</h3>
                            </div>
                            <StatusBadge :tone="source.active ? 'ok' : 'neutral'">
                                {{ source.active ? 'Active' : 'Paused' }}
                            </StatusBadge>
                        </div>

                        <dl class="flex flex-col gap-3 text-sm">
                            <div>
                                <dt class="text-xs text-muted">Endpoint URL</dt>
                                <dd class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                                    <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ source.url }}</span>
                                    <CopyTextButton :value="source.url" label="Copy URL" />
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Signing secret</dt>
                                <dd class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                                    <span class="min-w-0 flex-1 truncate font-mono text-xs">
                                        {{
                                            revealedSecrets.includes(source.id) ? source.secret : masked(source.secret)
                                        }}
                                    </span>
                                    <UTooltip :text="revealedSecrets.includes(source.id) ? 'Hide' : 'Reveal'">
                                        <UButton
                                            :icon="
                                                revealedSecrets.includes(source.id)
                                                    ? 'i-lucide-eye-off'
                                                    : 'i-lucide-eye'
                                            "
                                            color="neutral"
                                            variant="ghost"
                                            size="xs"
                                            :aria-label="
                                                revealedSecrets.includes(source.id) ? 'Hide secret' : 'Reveal secret'
                                            "
                                            @click="revealedSecrets = toggle(revealedSecrets, source.id)"
                                        />
                                    </UTooltip>
                                    <CopyTextButton :value="source.secret" label="Copy secret" />
                                </dd>
                            </div>
                        </dl>

                        <UFormField
                            label="Sender's signing key"
                            help="Only needed when the sending service signs requests with its own key."
                            :ui="{ label: 'text-xs font-normal text-muted' }"
                        >
                            <div class="flex gap-2">
                                <UInput
                                    v-model="senderKeys[source.id]"
                                    :type="revealedKeys.includes(source.id) ? 'text' : 'password'"
                                    placeholder="Not set"
                                    class="min-w-0 flex-1"
                                    :ui="{ base: 'font-mono text-xs', trailing: 'pe-1' }"
                                >
                                    <template v-if="senderKeys[source.id]" #trailing>
                                        <UButton
                                            :icon="
                                                revealedKeys.includes(source.id) ? 'i-lucide-eye-off' : 'i-lucide-eye'
                                            "
                                            color="neutral"
                                            variant="link"
                                            size="xs"
                                            :aria-label="revealedKeys.includes(source.id) ? 'Hide key' : 'Reveal key'"
                                            @click="revealedKeys = toggle(revealedKeys, source.id)"
                                        />
                                    </template>
                                </UInput>
                                <UButton label="Save" color="neutral" variant="outline" />
                            </div>
                        </UFormField>

                        <div class="grid grid-cols-3 gap-3 border-t border-default pt-4 text-sm">
                            <div>
                                <div class="text-xs text-muted">Last received</div>
                                <div class="mt-0.5 tabular-nums">
                                    {{ source.last_received_at ? formatDateTime(source.last_received_at) : 'Never' }}
                                </div>
                            </div>
                            <div>
                                <div class="text-xs text-muted">Events received</div>
                                <div class="mt-0.5 tabular-nums">{{ formatNumber(source.events_received) }}</div>
                            </div>
                            <div>
                                <div class="text-xs text-muted">Suppressions added</div>
                                <Link
                                    :href="`/suppressions?sources[]=webhook:${source.id}`"
                                    class="mt-0.5 block text-primary tabular-nums hover:underline"
                                >
                                    {{ formatNumber(source.suppressions_added) }}
                                </Link>
                            </div>
                        </div>
                    </UCard>
                </div>
            </SettingsSection>

            <SettingsSection
                title="Outgoing endpoints"
                description="Waystation sends signed events to these URLs. An event never goes back to the source it came from."
            >
                <template #aside>
                    <UButton
                        label="Add endpoint"
                        icon="i-lucide-plus"
                        color="neutral"
                        variant="outline"
                        @click="endpointOpen = true"
                    />
                </template>

                <div class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
                    <Link
                        v-for="endpoint in endpoints"
                        :key="endpoint.id"
                        :href="`/settings/webhooks/endpoints/${endpoint.id}`"
                        class="flex flex-col gap-3 px-5 py-4 transition hover:bg-elevated/50 md:flex-row md:items-center"
                    >
                        <div class="min-w-0 flex-1">
                            <div class="flex items-center gap-2">
                                <span class="font-medium text-highlighted">{{ endpoint.name }}</span>
                                <StatusBadge v-if="!endpoint.active" tone="neutral">Disabled</StatusBadge>
                                <StatusBadge v-else-if="endpoint.failed_24h" tone="danger">
                                    {{ endpoint.failed_24h }} failed in 24 hours
                                </StatusBadge>
                            </div>
                            <div class="mt-0.5 truncate font-mono text-xs text-muted">{{ endpoint.url }}</div>
                            <div class="mt-2 flex flex-wrap gap-1.5">
                                <UBadge
                                    v-for="event in endpoint.events"
                                    :key="event"
                                    color="neutral"
                                    variant="outline"
                                    class="font-mono font-normal"
                                >
                                    {{ event }}
                                </UBadge>
                            </div>
                        </div>
                        <div class="shrink-0 text-sm md:w-56 md:text-right">
                            <template v-if="endpoint.last_delivery">
                                <div class="text-xs text-muted">Last delivery</div>
                                <div class="mt-0.5 flex items-center gap-2 md:justify-end">
                                    <StatusBadge :tone="endpoint.last_delivery.status < 300 ? 'ok' : 'danger'">
                                        {{ endpoint.last_delivery.status }}
                                    </StatusBadge>
                                    <span class="text-muted tabular-nums">
                                        {{ formatDateTime(endpoint.last_delivery.at) }}
                                    </span>
                                </div>
                            </template>
                            <span v-else class="text-dimmed">No deliveries yet</span>
                        </div>
                        <UIcon name="i-lucide-chevron-right" class="hidden size-4 text-dimmed md:block" />
                    </Link>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal v-model:open="sourceOpen" :title="sourceCreated ? 'Source created' : 'Add incoming source'">
        <template #body>
            <UFormField v-if="!sourceCreated" label="Name" required>
                <UInput v-model="sourceName" placeholder="For example, Billing app" class="w-full" />
            </UFormField>
            <div v-else class="flex flex-col gap-4 text-sm">
                <p class="text-muted">
                    Add this URL and secret to the system that sends the events. The secret is shown again on the
                    source's card.
                </p>
                <div>
                    <div class="text-xs text-muted">Endpoint URL</div>
                    <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                        <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ newSource.url }}</span>
                        <CopyTextButton :value="newSource.url" label="Copy URL" />
                    </div>
                </div>
                <div>
                    <div class="text-xs text-muted">Signing secret</div>
                    <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                        <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ newSource.secret }}</span>
                        <CopyTextButton :value="newSource.secret" label="Copy secret" />
                    </div>
                </div>
            </div>
        </template>
        <template #footer>
            <div v-if="!sourceCreated" class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="sourceOpen = false" />
                <UButton label="Add source" :disabled="!sourceName.trim()" @click="sourceCreated = true" />
            </div>
            <div v-else class="flex w-full justify-end">
                <UButton label="Done" @click="sourceOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="endpointOpen" title="Add outgoing endpoint">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Name" required>
                    <UInput v-model="newEndpoint.name" placeholder="For example, Data warehouse" class="w-full" />
                </UFormField>
                <UFormField label="URL" required help="Waystation sends a POST request here for each event.">
                    <UInput v-model="newEndpoint.url" type="url" placeholder="https://" class="w-full" />
                </UFormField>
                <UFormField label="Events">
                    <UCheckboxGroup v-model="newEndpoint.events" :items="eventOptions" :ui="{ label: 'font-mono' }" />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="endpointOpen = false" />
                <UButton
                    label="Add endpoint"
                    :disabled="!newEndpoint.name || !newEndpoint.url || !newEndpoint.events.length"
                    @click="endpointOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
