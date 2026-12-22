<script setup lang="ts">
import type { DropdownMenuItem, FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SecretField from '@/components/SecretField.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, plural } from '@/lib/format';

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
    last_delivery: { status: number | null; at: string } | null;
    failed_24h: number;
}

const props = defineProps<{
    sources: Source[];
    endpoints: Endpoint[];
    events: { value: string; description: string }[];
}>();

const savedKeys = ref(
    Object.fromEntries(props.sources.map((source) => [source.id, source.sender_key ? source.sender_key : ''])),
);
const senderKeys = ref({ ...savedKeys.value });
const revealedKeys = ref<number[]>([]);

function toggleKey(id: number) {
    revealedKeys.value = revealedKeys.value.includes(id)
        ? revealedKeys.value.filter((item) => item !== id)
        : [...revealedKeys.value, id];
}

function saveKey(source: Source) {
    router.patch(
        `/settings/webhooks/sources/${source.id}`,
        { sender_key: senderKeys.value[source.id] },
        {
            preserveScroll: true,
            onSuccess: () => {
                savedKeys.value[source.id] = senderKeys.value[source.id];
            },
        },
    );
}

const confirm = useConfirm();

function setSourceActive(source: Source) {
    router.patch(`/settings/webhooks/sources/${source.id}`, { active: !source.active }, { preserveScroll: true });
}

async function deleteSource(source: Source) {
    const approved = await confirm({
        title: `Delete ${source.name}?`,
        description:
            "Its URL stops accepting events right away. Suppressions it already added stay on the list. This can't be undone.",
        confirmLabel: 'Delete source',
    });
    if (approved) {
        router.delete(`/settings/webhooks/sources/${source.id}`, { preserveScroll: true });
    }
}

function sourceActions(source: Source): DropdownMenuItem[] {
    return [
        {
            label: source.active ? 'Pause' : 'Resume',
            icon: source.active ? 'i-lucide-pause' : 'i-lucide-play',
            onSelect: () => setSourceActive(source),
        },
        { label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => deleteSource(source) },
    ];
}

const sourceOpen = ref(false);
const sourceCreated = ref(false);
const creatingSource = ref(false);
const sourceForm = ref({ name: '' });

function openSource() {
    sourceErrors.value = {};
    sourceForm.value = { name: '' };
    sourceCreated.value = false;
    sourceOpen.value = true;
}

function validateSource(state: { name: string }): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Name the system that sends these events.' }];
}

const sourceErrors = ref<Record<string, string>>({});
const endpointErrors = ref<Record<string, string>>({});
const newSource = computed(() => props.sources[props.sources.length - 1]);

function createSource() {
    router.post('/settings/webhooks/sources', sourceForm.value, {
        preserveScroll: true,
        onStart: () => (creatingSource.value = true),
        onFinish: () => (creatingSource.value = false),
        onError: (errors) => (sourceErrors.value = errors),
        onSuccess: () => {
            sourceErrors.value = {};
            senderKeys.value[newSource.value.id] = '';
            savedKeys.value[newSource.value.id] = '';
            sourceCreated.value = true;
        },
    });
}

const endpointOpen = ref(false);
const creatingEndpoint = ref(false);
const newEndpoint = ref({ name: '', url: '', events: props.events.map((event) => event.value) });
const eventOptions = props.events.map((event) => ({
    value: event.value,
    label: event.value,
    description: event.description,
}));

function openEndpoint() {
    endpointErrors.value = {};
    newEndpoint.value = { name: '', url: '', events: props.events.map((event) => event.value) };
    endpointOpen.value = true;
}

function validateEndpoint(state: typeof newEndpoint.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.name.trim()) {
        errors.push({ name: 'name', message: 'Enter a name.' });
    }
    if (!/^https:\/\/\S+$/.test(state.url)) {
        errors.push({ name: 'url', message: 'Enter an https:// URL.' });
    }
    if (!state.events.length) {
        errors.push({ name: 'events', message: 'Pick at least one event.' });
    }

    return errors;
}

function createEndpoint() {
    router.post('/settings/webhooks/endpoints', newEndpoint.value, {
        onStart: () => (creatingEndpoint.value = true),
        onFinish: () => (creatingEndpoint.value = false),
        onError: (errors) => (endpointErrors.value = errors),
    });
}
</script>

<template>
    <Head title="Webhooks" />

    <SettingsLayout>
        <div>
            <SettingsSection title="Incoming sources" stacked>
                <template #actions>
                    <UButton label="Add source" icon="i-lucide-plus" @click="openSource" />
                </template>

                <div
                    v-if="!sources.length"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                >
                    <UIcon name="i-lucide-arrow-down-to-line" class="size-6 text-muted" />
                    <p class="text-sm text-muted">
                        No incoming sources yet. Add one for each system that sends email for your company.
                    </p>
                    <UButton label="Add source" icon="i-lucide-plus" @click="openSource" />
                </div>

                <div v-else class="grid grid-cols-1 gap-4 xl:grid-cols-2">
                    <article
                        v-for="source in sources"
                        :key="source.id"
                        class="flex flex-col gap-4 rounded-md border border-default bg-default p-4"
                    >
                        <div class="flex items-start justify-between gap-3">
                            <div class="flex min-w-0 items-center gap-3">
                                <span
                                    class="grid size-9 shrink-0 place-items-center rounded-md bg-primary/10 text-primary"
                                >
                                    <UIcon name="i-lucide-arrow-down-to-line" class="size-5" />
                                </span>
                                <h3 class="truncate text-sm font-semibold text-highlighted">{{ source.name }}</h3>
                            </div>
                            <div class="flex items-center gap-1">
                                <StatusBadge :tone="source.active ? 'ok' : 'neutral'">
                                    {{ source.active ? 'Active' : 'Paused' }}
                                </StatusBadge>
                                <UDropdownMenu :items="sourceActions(source)" :content="{ align: 'end' }">
                                    <UButton
                                        icon="i-lucide-ellipsis"
                                        color="neutral"
                                        variant="ghost"
                                        size="xs"
                                        :aria-label="`Actions for ${source.name}`"
                                    />
                                </UDropdownMenu>
                            </div>
                        </div>

                        <div class="flex flex-col gap-3 text-sm">
                            <div>
                                <div class="text-xs text-muted">Endpoint URL</div>
                                <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                                    <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">
                                        {{ source.url }}
                                    </code>
                                    <CopyTextButton :value="source.url" label="Copy URL" />
                                </div>
                            </div>
                            <div>
                                <div class="text-xs text-muted">Signing secret</div>
                                <SecretField :value="source.secret" label="Signing secret" class="mt-1" />
                            </div>
                        </div>

                        <UFormField
                            label="Sender's signing key"
                            :name="`sender_key_${source.id}`"
                            :ui="{ label: 'text-xs font-normal text-muted' }"
                        >
                            <div class="flex gap-2">
                                <UInput
                                    v-model="senderKeys[source.id]"
                                    :type="revealedKeys.includes(source.id) ? 'text' : 'password'"
                                    placeholder="Not set"
                                    class="min-w-0 flex-1"
                                    autocomplete="new-password"
                                    spellcheck="false"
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
                                            :aria-label="revealedKeys.includes(source.id) ? 'Hide key' : 'Show key'"
                                            :aria-pressed="revealedKeys.includes(source.id)"
                                            @click="toggleKey(source.id)"
                                        />
                                    </template>
                                </UInput>
                                <UButton
                                    label="Save key"
                                    color="neutral"
                                    variant="outline"
                                    :disabled="senderKeys[source.id] === savedKeys[source.id]"
                                    @click="saveKey(source)"
                                />
                            </div>
                        </UFormField>

                        <dl class="grid grid-cols-1 gap-3 border-t border-default pt-4 text-sm sm:grid-cols-3">
                            <div>
                                <dt class="text-xs text-muted">Last received</dt>
                                <dd class="mt-0.5 tabular-nums">
                                    {{ source.last_received_at ? formatDateTime(source.last_received_at) : 'Never' }}
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Events received</dt>
                                <dd class="mt-0.5 tabular-nums">{{ formatNumber(source.events_received) }}</dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Suppressions added</dt>
                                <dd class="mt-0.5">
                                    <Link
                                        :href="`/suppressions?sources[]=webhook:${source.id}`"
                                        class="text-primary tabular-nums hover:underline"
                                    >
                                        {{ formatNumber(source.suppressions_added) }}
                                    </Link>
                                </dd>
                            </div>
                        </dl>
                    </article>
                </div>
            </SettingsSection>

            <SettingsSection title="Outgoing endpoints" stacked>
                <template #actions>
                    <UButton label="Add endpoint" icon="i-lucide-plus" @click="openEndpoint" />
                </template>

                <div
                    v-if="!endpoints.length"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                >
                    <UIcon name="i-lucide-arrow-up-from-line" class="size-6 text-muted" />
                    <p class="text-sm text-muted">
                        No outgoing endpoints yet. Add one to send suppression and subscription changes to another
                        system.
                    </p>
                    <UButton label="Add endpoint" icon="i-lucide-plus" @click="openEndpoint" />
                </div>

                <ul v-else class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
                    <li v-for="endpoint in endpoints" :key="endpoint.id">
                        <Link
                            :href="`/settings/webhooks/endpoints/${endpoint.id}`"
                            class="flex flex-col gap-3 px-5 py-4 transition-colors hover:bg-elevated/50 focus-visible:bg-elevated/50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary md:flex-row md:items-center"
                        >
                            <div class="min-w-0 flex-1">
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="font-medium text-highlighted">{{ endpoint.name }}</span>
                                    <StatusBadge v-if="!endpoint.active" tone="neutral">Disabled</StatusBadge>
                                    <StatusBadge v-else-if="endpoint.failed_24h" tone="danger">
                                        {{ plural(endpoint.failed_24h, 'failure') }} in 24 hours
                                    </StatusBadge>
                                </div>
                                <div class="mt-0.5 truncate font-mono text-xs text-muted" translate="no">
                                    {{ endpoint.url }}
                                </div>
                                <div class="mt-2 flex flex-wrap gap-1.5">
                                    <UBadge
                                        v-for="event in endpoint.events"
                                        :key="event"
                                        color="neutral"
                                        variant="outline"
                                        class="font-mono font-normal"
                                        translate="no"
                                    >
                                        {{ event }}
                                    </UBadge>
                                </div>
                            </div>
                            <div class="shrink-0 text-sm md:w-56 md:text-right">
                                <template v-if="endpoint.last_delivery">
                                    <div class="text-xs text-muted">Last delivery</div>
                                    <div class="mt-0.5 flex items-center gap-2 md:justify-end">
                                        <StatusBadge
                                            :tone="
                                                endpoint.last_delivery.status && endpoint.last_delivery.status < 300
                                                    ? 'ok'
                                                    : 'danger'
                                            "
                                        >
                                            {{ endpoint.last_delivery.status || 'No response' }}
                                        </StatusBadge>
                                        <span class="text-muted tabular-nums">
                                            {{ formatDateTime(endpoint.last_delivery.at) }}
                                        </span>
                                    </div>
                                </template>
                                <span v-else class="text-muted">No deliveries yet</span>
                            </div>
                            <UIcon name="i-lucide-chevron-right" class="hidden size-4 text-muted md:block" />
                        </Link>
                    </li>
                </ul>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="sourceOpen"
        :title="sourceCreated ? 'Source created' : 'Add incoming source'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                v-if="!sourceCreated"
                id="source-form"
                :state="sourceForm"
                :validate="validateSource"
                @submit="createSource"
            >
                <UFormField label="Name" name="name" required :error="sourceErrors.name">
                    <UInput
                        v-model="sourceForm.name"
                        placeholder="For example, Billing app"
                        class="w-full"
                        autocomplete="off"
                    />
                </UFormField>
            </UForm>
            <div v-else class="flex flex-col gap-4 text-sm">
                <p class="text-muted">
                    Add this URL and secret to the system that sends the events. The secret is shown again on the
                    source's card.
                </p>
                <div>
                    <div class="text-xs text-muted">Endpoint URL</div>
                    <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                        <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">{{
                            newSource.url
                        }}</code>
                        <CopyTextButton :value="newSource.url" label="Copy URL" />
                    </div>
                </div>
                <div>
                    <div class="text-xs text-muted">Signing secret</div>
                    <SecretField :value="newSource.secret" label="Signing secret" class="mt-1" />
                </div>
            </div>
        </template>
        <template #footer>
            <template v-if="!sourceCreated">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="sourceOpen = false" />
                <UButton type="submit" form="source-form" label="Add source" :loading="creatingSource" />
            </template>
            <UButton v-else label="Done" @click="sourceOpen = false" />
        </template>
    </UModal>

    <UModal v-model:open="endpointOpen" title="Add outgoing endpoint" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="endpoint-form"
                :state="newEndpoint"
                :validate="validateEndpoint"
                class="flex flex-col gap-5"
                @submit="createEndpoint"
            >
                <UFormField label="Name" name="name" required :error="endpointErrors.name">
                    <UInput
                        v-model="newEndpoint.name"
                        placeholder="For example, Data warehouse"
                        class="w-full"
                        autocomplete="off"
                    />
                </UFormField>
                <UFormField label="URL" name="url" required :error="endpointErrors.url">
                    <UInput
                        v-model="newEndpoint.url"
                        type="url"
                        placeholder="https://…"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                        inputmode="url"
                        :ui="{ base: 'font-mono' }"
                    />
                </UFormField>
                <UFormField label="Events" name="events" required :error="endpointErrors.events">
                    <UCheckboxGroup v-model="newEndpoint.events" :items="eventOptions" :ui="{ label: 'font-mono' }" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="endpointOpen = false" />
            <UButton type="submit" form="endpoint-form" label="Add endpoint" :loading="creatingEndpoint" />
        </template>
    </UModal>
</template>
