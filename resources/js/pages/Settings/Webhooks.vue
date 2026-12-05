<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber } from '@/lib/format';

interface Source {
    id: number;
    name: string;
    format: 'generic' | 'mandrill';
    url: string;
    secret: string;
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
}>();

const formats = { generic: 'Generic JSON', mandrill: 'Mandrill' };
const revealed = ref<number[]>([]);

function masked(secret: string) {
    return `${'•'.repeat(20)}${secret.slice(-4)}`;
}

function toggleReveal(id: number) {
    revealed.value = revealed.value.includes(id)
        ? revealed.value.filter((item) => item !== id)
        : [...revealed.value, id];
}

const sourceOpen = ref(false);
const newSource = ref({ name: '', format: 'generic', mandrillKey: '', registeredUrl: '' });
const formatOptions = [
    { value: 'generic', label: 'Generic JSON', description: 'Any system posts signed JSON with a shared secret' },
    { value: 'mandrill', label: 'Mandrill', description: "Accepts Mandrill's own webhook format and signature" },
];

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

    <PageHeader
        title="Webhooks"
        description="Keep the suppression list the same across every system that sends email for your company."
    />

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-end justify-between gap-3">
            <div>
                <h2 class="font-semibold text-highlighted">Incoming sources</h2>
                <p class="text-sm text-muted">
                    Other senders report bounces, complaints and unsubscribes here. Incoming webhooks only add
                    suppressions, they never remove one.
                </p>
            </div>
            <UButton
                label="Add source"
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                @click="sourceOpen = true"
            />
        </div>

        <div class="grid gap-4 lg:grid-cols-2">
            <UCard v-for="source in sources" :key="source.id" :ui="{ body: 'flex flex-col gap-4' }">
                <div class="flex items-start justify-between gap-3">
                    <div class="flex items-center gap-3">
                        <span class="grid size-9 place-items-center rounded-md bg-primary/10 text-primary">
                            <UIcon name="i-lucide-arrow-down-to-line" class="size-5" />
                        </span>
                        <div>
                            <h3 class="font-semibold text-highlighted">{{ source.name }}</h3>
                            <p class="text-xs text-muted">{{ formats[source.format] }}</p>
                        </div>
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
                        <dt class="text-xs text-muted">
                            {{ source.format === 'mandrill' ? 'Mandrill webhook key' : 'Signing secret' }}
                        </dt>
                        <dd class="mt-1 flex items-center gap-1 rounded-md bg-elevated px-2.5 py-1">
                            <span class="min-w-0 flex-1 truncate font-mono text-xs">
                                {{ revealed.includes(source.id) ? source.secret : masked(source.secret) }}
                            </span>
                            <UTooltip :text="revealed.includes(source.id) ? 'Hide' : 'Reveal'">
                                <UButton
                                    :icon="revealed.includes(source.id) ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="revealed.includes(source.id) ? 'Hide secret' : 'Reveal secret'"
                                    @click="toggleReveal(source.id)"
                                />
                            </UTooltip>
                            <CopyTextButton :value="source.secret" label="Copy secret" />
                        </dd>
                    </div>
                </dl>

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
    </section>

    <section class="flex flex-col gap-3">
        <div class="flex flex-wrap items-end justify-between gap-3">
            <div>
                <h2 class="font-semibold text-highlighted">Outgoing endpoints</h2>
                <p class="text-sm text-muted">
                    Waystation posts events to these URLs, signed with HMAC-SHA256. An event never goes back to the
                    source it came from.
                </p>
            </div>
            <UButton
                label="Add endpoint"
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                @click="endpointOpen = true"
            />
        </div>

        <div class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
            <Link
                v-for="endpoint in endpoints"
                :key="endpoint.id"
                :href="`/webhooks/endpoints/${endpoint.id}`"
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
                            <span class="text-muted tabular-nums">{{ formatDateTime(endpoint.last_delivery.at) }}</span>
                        </div>
                    </template>
                    <span v-else class="text-dimmed">No deliveries yet</span>
                </div>
                <UIcon name="i-lucide-chevron-right" class="hidden size-4 text-dimmed md:block" />
            </Link>
        </div>
    </section>

    <UModal v-model:open="sourceOpen" title="Add incoming source">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Name" required>
                    <UInput
                        v-model="newSource.name"
                        placeholder="For example, Mandrill or Billing app"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Format">
                    <URadioGroup v-model="newSource.format" :items="formatOptions" variant="card" />
                </UFormField>
                <template v-if="newSource.format === 'mandrill'">
                    <UFormField
                        label="Mandrill webhook key"
                        help="Shown in Mandrill under Settings, Webhooks, after you add the webhook."
                        required
                    >
                        <UInput v-model="newSource.mandrillKey" type="password" class="w-full" />
                    </UFormField>
                    <UFormField
                        label="URL registered in Mandrill"
                        help="Mandrill signs the exact URL you registered, so enter it as typed there, including any query string."
                        required
                    >
                        <UInput v-model="newSource.registeredUrl" placeholder="https://" class="w-full" />
                    </UFormField>
                </template>
                <p v-else class="text-xs text-muted">
                    A signing secret is created when you save. Use it to sign each request body with HMAC-SHA256.
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="sourceOpen = false" />
                <UButton label="Add source" :disabled="!newSource.name" @click="sourceOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="endpointOpen" title="Add outgoing endpoint">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Name" required>
                    <UInput v-model="newEndpoint.name" placeholder="For example, Data warehouse" class="w-full" />
                </UFormField>
                <UFormField label="URL" required>
                    <UInput v-model="newEndpoint.url" placeholder="https://" class="w-full" />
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
                    :disabled="!newEndpoint.url || !newEndpoint.events.length"
                    @click="endpointOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
