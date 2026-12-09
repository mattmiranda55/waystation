<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { createReusableTemplate } from '@vueuse/core';
import { computed, ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import CopyTextButton from '@/components/CopyTextButton.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, plural } from '@/lib/format';
import type { Role } from '@/types';

interface Message {
    title: string;
    text: string | null;
    fields: { label: string; value: string }[];
    actions: { label: string; primary: boolean }[];
    context: string | null;
    timeline?: { title: string; at: string }[];
}

interface Channel {
    id: string;
    name: string;
    private: boolean;
}

interface Rule {
    id: number;
    event: string;
    channel: string;
    active: boolean;
    last_posted_at: string | null;
}

interface Person {
    slack_id: string;
    name: string;
    handle: string;
    email: string;
    user: { id: number; name: string; role: Role } | null;
}

const props = defineProps<{
    connected: boolean;
    workspace: { name: string; domain: string; app_id: string; connected_by: string; connected_at: string };
    setup: { manifest: string; slack_url: string };
    channels: Channel[];
    events: { value: string; label: string }[];
    rules: Rule[];
    previews: Record<string, Message>;
    people: Person[];
    command: { name: string; examples: { input: string; label: string }[] };
    lookupPreview: Message;
    claimedPreview: Message;
    actions: { key: string; label: string; icon: string; appears_on: string[]; enabled: boolean }[];
}>();

const [DefineMessage, MessageCard] = createReusableTemplate<{ message: Message }>();

const toast = useToast();
const confirm = useConfirm();

const connected = ref(props.connected);

async function disconnect() {
    const approved = await confirm({
        title: `Disconnect ${props.workspace.name}?`,
        description:
            'Notifications stop posting and /waystation stops working. Notification rules are kept if you connect again.',
        confirmLabel: 'Disconnect',
    });
    if (approved) {
        connected.value = false;
        toast.add({ title: 'Slack disconnected', icon: 'i-lucide-unplug' });
    }
}

const credentials = ref({ client_id: '', client_secret: '', signing_secret: '' });
const connecting = ref(false);

function validateCredentials(state: typeof credentials.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.client_id.trim()) {
        errors.push({ name: 'client_id', message: 'Paste the client ID.' });
    }
    if (!state.client_secret.trim()) {
        errors.push({ name: 'client_secret', message: 'Paste the client secret.' });
    }
    if (!state.signing_secret.trim()) {
        errors.push({ name: 'signing_secret', message: 'Paste the signing secret.' });
    }

    return errors;
}

function connect() {
    connecting.value = true;
    setTimeout(() => {
        connecting.value = false;
        connected.value = true;
        credentials.value = { client_id: '', client_secret: '', signing_secret: '' };
        toast.add({ title: `Connected to ${props.workspace.name}`, color: 'success', icon: 'i-lucide-check' });
    }, 600);
}

const rules = ref(props.rules.map((rule) => ({ ...rule })));

const channelItems = props.channels.map((channel) => ({
    value: channel.id,
    label: channel.name,
    icon: channel.private ? 'i-lucide-lock' : 'i-lucide-hash',
}));

function channelOf(id: string) {
    return props.channels.find((channel) => channel.id === id) as Channel;
}

function eventLabel(value: string) {
    return (props.events.find((event) => event.value === value) as { label: string }).label;
}

function toggleRule(rule: Rule, active: boolean) {
    rule.active = active;
    toast.add({
        title: `${eventLabel(rule.event)} posts to #${channelOf(rule.channel).name} ${active ? 'resumed' : 'paused'}`,
        icon: active ? 'i-lucide-play' : 'i-lucide-pause',
    });
}

function sendTest(event: string, channel: string) {
    toast.add({
        title: `Test post sent to #${channelOf(channel).name}`,
        description: `A sample ${eventLabel(event).toLowerCase()} message.`,
        color: 'success',
        icon: 'i-lucide-send',
    });
}

async function removeRule(rule: Rule) {
    const approved = await confirm({
        title: 'Remove this rule?',
        description: `${eventLabel(rule.event)} stops posting to #${channelOf(rule.channel).name}.`,
        confirmLabel: 'Remove rule',
    });
    if (approved) {
        rules.value = rules.value.filter((item) => item.id !== rule.id);
        toast.add({ title: 'Rule removed', icon: 'i-lucide-trash-2' });
    }
}

const ruleOpen = ref(false);
const savingRule = ref(false);
const editingId = ref<number | null>(null);
const ruleForm = ref<{ event: string | undefined; channel: string | undefined }>({
    event: undefined,
    channel: undefined,
});

function openRule(rule?: Rule) {
    editingId.value = rule ? rule.id : null;
    ruleForm.value = rule ? { event: rule.event, channel: rule.channel } : { event: undefined, channel: undefined };
    ruleOpen.value = true;
}

function validateRule(state: typeof ruleForm.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.event) {
        errors.push({ name: 'event', message: 'Pick an event.' });
    }
    if (!state.channel) {
        errors.push({ name: 'channel', message: 'Pick a channel.' });
    }
    const duplicate = rules.value.some(
        (rule) => rule.id !== editingId.value && rule.event === state.event && rule.channel === state.channel,
    );
    if (state.event && state.channel && duplicate) {
        errors.push({
            name: 'channel',
            message: `${eventLabel(state.event)} already posts to #${channelOf(state.channel).name}.`,
        });
    }

    return errors;
}

function saveRule() {
    const event = ruleForm.value.event as string;
    const channel = ruleForm.value.channel as string;
    savingRule.value = true;
    setTimeout(() => {
        savingRule.value = false;
        ruleOpen.value = false;
        const existing = rules.value.find((rule) => rule.id === editingId.value);
        if (existing) {
            existing.event = event;
            existing.channel = channel;
        } else {
            rules.value.push({ id: Date.now(), event, channel, active: true, last_posted_at: null });
        }
        toast.add({
            title: existing ? 'Rule saved' : `${eventLabel(event)} now posts to #${channelOf(channel).name}`,
            color: 'success',
            icon: 'i-lucide-check',
        });
    }, 400);
}

const peopleFilter = ref('all');
const peopleTabs = [
    { label: 'All', value: 'all' },
    { label: 'Matched', value: 'matched' },
    { label: 'Not matched', value: 'unmatched' },
];
const unmatchedCount = props.people.filter((person) => !person.user).length;
const visiblePeople = computed(() => {
    if (peopleFilter.value === 'matched') {
        return props.people.filter((person) => person.user);
    }
    if (peopleFilter.value === 'unmatched') {
        return props.people.filter((person) => !person.user);
    }

    return props.people;
});

const peopleColumns: TableColumn<Person>[] = [
    { accessorKey: 'name', header: 'Slack user' },
    { accessorKey: 'email', header: 'Slack email' },
    { id: 'user', header: 'Waystation user' },
];

const roles: Record<Role, string> = { admin: 'Admin', manager: 'Manager', marketing: 'Marketing', member: 'Member' };

const refreshing = ref(false);

function refreshPeople() {
    refreshing.value = true;
    setTimeout(() => {
        refreshing.value = false;
        toast.add({ title: 'People refreshed from Slack', color: 'success', icon: 'i-lucide-check' });
    }, 500);
}

const actionStates = ref(Object.fromEntries(props.actions.map((action) => [action.key, action.enabled])));

function toggleAction(action: { key: string; label: string }, enabled: boolean) {
    actionStates.value[action.key] = enabled;
    toast.add({ title: `${action.label} buttons turned ${enabled ? 'on' : 'off'}`, icon: 'i-lucide-check' });
}
</script>

<template>
    <Head title="Slack" />

    <DefineMessage v-slot="{ message }">
        <div class="flex gap-3 rounded-md border border-default bg-default p-4">
            <AppLogo :size="36" :wordmark="false" />
            <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                    <span class="text-sm font-semibold text-highlighted">Waystation</span>
                    <UBadge label="App" color="neutral" variant="soft" size="sm" />
                </div>
                <div class="mt-2 border-l-2 border-primary/40 pl-3">
                    <p class="text-sm font-semibold break-words text-highlighted">{{ message.title }}</p>
                    <p v-if="message.text" class="mt-1 text-sm break-words">{{ message.text }}</p>
                    <dl
                        v-if="message.fields.length"
                        class="mt-3 grid grid-cols-1 gap-x-6 gap-y-2 text-sm sm:grid-cols-2"
                    >
                        <div v-for="field in message.fields" :key="field.label" class="min-w-0">
                            <dt class="text-xs font-semibold text-highlighted">{{ field.label }}</dt>
                            <dd class="break-words">{{ field.value }}</dd>
                        </div>
                    </dl>
                    <ul v-if="message.timeline" class="mt-3 flex flex-col gap-1 text-sm">
                        <li v-for="item in message.timeline" :key="item.title" class="flex flex-wrap gap-x-2">
                            <span class="text-muted tabular-nums">{{ formatDateTime(item.at) }}</span>
                            <span>{{ item.title }}</span>
                        </li>
                    </ul>
                    <div v-if="message.actions.length" class="mt-3 flex flex-wrap gap-2" aria-hidden="true">
                        <span
                            v-for="action in message.actions"
                            :key="action.label"
                            class="rounded-md border px-2.5 py-1 text-xs font-medium"
                            :class="
                                action.primary
                                    ? 'border-primary bg-primary text-inverted'
                                    : 'border-accented bg-default text-highlighted'
                            "
                        >
                            {{ action.label }}
                        </span>
                    </div>
                    <p v-if="message.context" class="mt-2 text-xs text-muted">{{ message.context }}</p>
                </div>
            </div>
        </div>
    </DefineMessage>

    <SettingsLayout>
        <div>
            <SettingsSection title="Workspace" stacked>
                <template v-if="connected" #actions>
                    <UButton
                        label="Disconnect"
                        icon="i-lucide-unplug"
                        color="error"
                        variant="ghost"
                        @click="disconnect"
                    />
                </template>

                <div v-if="connected" class="rounded-md border border-default bg-default">
                    <div class="flex flex-wrap items-center gap-3 p-4">
                        <span class="grid size-10 shrink-0 place-items-center rounded-md bg-primary/10 text-primary">
                            <UIcon name="i-lucide-slack" class="size-5" />
                        </span>
                        <div class="min-w-0 flex-1">
                            <h3 class="text-sm font-semibold text-highlighted">{{ workspace.name }}</h3>
                            <p class="truncate font-mono text-xs text-muted" translate="no">{{ workspace.domain }}</p>
                        </div>
                        <StatusBadge tone="ok">Connected</StatusBadge>
                    </div>
                    <dl class="grid grid-cols-1 gap-3 border-t border-default px-4 py-3 text-sm sm:grid-cols-3">
                        <div>
                            <dt class="text-xs text-muted">Connected by</dt>
                            <dd class="mt-0.5">{{ workspace.connected_by }}</dd>
                        </div>
                        <div>
                            <dt class="text-xs text-muted">Connected on</dt>
                            <dd class="mt-0.5">{{ formatDate(workspace.connected_at) }}</dd>
                        </div>
                        <div class="min-w-0">
                            <dt class="text-xs text-muted">Slack app ID</dt>
                            <dd class="mt-0.5 flex items-center gap-1">
                                <span class="truncate font-mono text-xs" translate="no">{{ workspace.app_id }}</span>
                                <CopyTextButton :value="workspace.app_id" label="Copy app ID" />
                            </dd>
                        </div>
                    </dl>
                </div>

                <ol v-else class="divide-y divide-default rounded-md border border-default bg-default">
                    <li class="flex gap-3 p-4">
                        <span
                            class="grid size-6 shrink-0 place-items-center rounded-full bg-elevated text-xs font-semibold text-highlighted"
                        >
                            1
                        </span>
                        <div class="flex min-w-0 flex-1 flex-col gap-3">
                            <h3 class="text-sm font-medium text-highlighted">Create a Slack app from this manifest</h3>
                            <div class="relative">
                                <pre
                                    class="max-h-64 overflow-auto rounded-md bg-elevated/60 p-3 pr-10 font-mono text-xs"
                                    translate="no"
                                    >{{ setup.manifest }}</pre>
                                <CopyTextButton
                                    :value="setup.manifest"
                                    label="Copy manifest"
                                    class="absolute top-1.5 right-1.5"
                                />
                            </div>
                            <div>
                                <UButton
                                    label="Open Slack app settings"
                                    trailing-icon="i-lucide-external-link"
                                    color="neutral"
                                    variant="outline"
                                    size="sm"
                                    :to="setup.slack_url"
                                    target="_blank"
                                />
                            </div>
                        </div>
                    </li>
                    <li class="flex gap-3 p-4">
                        <span
                            class="grid size-6 shrink-0 place-items-center rounded-full bg-elevated text-xs font-semibold text-highlighted"
                        >
                            2
                        </span>
                        <div class="flex min-w-0 flex-1 flex-col gap-3">
                            <h3 class="text-sm font-medium text-highlighted">Paste the app credentials</h3>
                            <UForm
                                id="slack-form"
                                :state="credentials"
                                :validate="validateCredentials"
                                class="grid grid-cols-1 gap-4 md:grid-cols-3"
                                @submit="connect"
                            >
                                <UFormField label="Client ID" name="client_id" required>
                                    <UInput
                                        v-model="credentials.client_id"
                                        class="w-full"
                                        autocomplete="off"
                                        spellcheck="false"
                                        :ui="{ base: 'font-mono' }"
                                    />
                                </UFormField>
                                <UFormField label="Client secret" name="client_secret" required>
                                    <UInput
                                        v-model="credentials.client_secret"
                                        type="password"
                                        class="w-full"
                                        autocomplete="new-password"
                                        spellcheck="false"
                                        :ui="{ base: 'font-mono' }"
                                    />
                                </UFormField>
                                <UFormField label="Signing secret" name="signing_secret" required>
                                    <UInput
                                        v-model="credentials.signing_secret"
                                        type="password"
                                        class="w-full"
                                        autocomplete="new-password"
                                        spellcheck="false"
                                        :ui="{ base: 'font-mono' }"
                                    />
                                </UFormField>
                            </UForm>
                            <p class="text-xs text-muted">
                                All three are under Basic Information, App Credentials, in your Slack app.
                            </p>
                        </div>
                    </li>
                    <li class="flex gap-3 p-4">
                        <span
                            class="grid size-6 shrink-0 place-items-center rounded-full bg-elevated text-xs font-semibold text-highlighted"
                        >
                            3
                        </span>
                        <div class="flex min-w-0 flex-1 flex-col gap-3">
                            <h3 class="text-sm font-medium text-highlighted">Install the app in your workspace</h3>
                            <div>
                                <UButton
                                    type="submit"
                                    form="slack-form"
                                    label="Connect Slack"
                                    icon="i-lucide-slack"
                                    :loading="connecting"
                                />
                            </div>
                        </div>
                    </li>
                </ol>
            </SettingsSection>

            <template v-if="connected">
                <SettingsSection title="Channel notifications" stacked>
                    <template #actions>
                        <UButton label="Add rule" icon="i-lucide-plus" @click="openRule()" />
                    </template>

                    <div
                        v-if="!rules.length"
                        class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                    >
                        <UIcon name="i-lucide-hash" class="size-6 text-muted" />
                        <p class="text-sm text-muted">
                            Nothing posts to Slack yet. Add a rule to send an event to a channel.
                        </p>
                        <UButton label="Add rule" icon="i-lucide-plus" @click="openRule()" />
                    </div>

                    <ul v-else class="divide-y divide-default rounded-md border border-default bg-default">
                        <li v-for="rule in rules" :key="rule.id" class="flex items-start gap-3 px-4 py-3">
                            <USwitch
                                :model-value="rule.active"
                                :aria-label="`Post ${eventLabel(rule.event)} to #${channelOf(rule.channel).name}`"
                                class="mt-0.5"
                                @update:model-value="toggleRule(rule, $event)"
                            />
                            <div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:items-center sm:gap-4">
                                <div class="min-w-0 flex-1">
                                    <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                                        <span class="font-medium text-highlighted">{{ eventLabel(rule.event) }}</span>
                                        <UIcon name="i-lucide-arrow-right" class="size-3.5 text-muted" />
                                        <span class="inline-flex items-center gap-1 font-mono text-xs" translate="no">
                                            <UIcon
                                                :name="
                                                    channelOf(rule.channel).private ? 'i-lucide-lock' : 'i-lucide-hash'
                                                "
                                                class="size-3.5 text-muted"
                                            />
                                            {{ channelOf(rule.channel).name }}
                                        </span>
                                        <StatusBadge v-if="!rule.active" tone="neutral">Paused</StatusBadge>
                                    </div>
                                    <div class="mt-0.5 text-xs text-muted tabular-nums">
                                        {{
                                            rule.last_posted_at
                                                ? `Last posted ${formatDateTime(rule.last_posted_at)}`
                                                : 'Nothing posted yet'
                                        }}
                                    </div>
                                </div>
                                <div class="-ml-2 flex items-center gap-1 sm:ml-0">
                                    <UButton
                                        label="Send test"
                                        icon="i-lucide-send"
                                        color="neutral"
                                        variant="ghost"
                                        size="sm"
                                        @click="sendTest(rule.event, rule.channel)"
                                    />
                                    <UButton
                                        icon="i-lucide-pencil"
                                        color="neutral"
                                        variant="ghost"
                                        size="sm"
                                        aria-label="Edit rule"
                                        @click="openRule(rule)"
                                    />
                                    <UButton
                                        icon="i-lucide-trash-2"
                                        color="neutral"
                                        variant="ghost"
                                        size="sm"
                                        aria-label="Remove rule"
                                        @click="removeRule(rule)"
                                    />
                                </div>
                            </div>
                        </li>
                    </ul>
                </SettingsSection>

                <SettingsSection title="People" stacked>
                    <template #actions>
                        <UButton
                            label="Refresh from Slack"
                            icon="i-lucide-refresh-cw"
                            color="neutral"
                            variant="outline"
                            :loading="refreshing"
                            @click="refreshPeople"
                        />
                    </template>

                    <div class="flex flex-col gap-4">
                        <UAlert
                            v-if="unmatchedCount"
                            color="warning"
                            variant="subtle"
                            icon="i-lucide-user-x"
                            :title="`${plural(unmatchedCount, 'person', 'people')} in Slack can't use Waystation from Slack`"
                            description="Their Slack email doesn't match a Waystation user, so they can't run /waystation or use message buttons. Give their Waystation user the same email they use in Slack."
                        />

                        <div class="overflow-hidden rounded-md border border-default bg-default">
                            <div
                                class="flex flex-wrap items-center justify-between gap-2 border-b border-default px-4 py-2.5 text-sm"
                            >
                                <span class="text-muted tabular-nums">
                                    {{ people.length - unmatchedCount }} of {{ people.length }} matched
                                </span>
                                <UTabs
                                    v-model="peopleFilter"
                                    :items="peopleTabs"
                                    :content="false"
                                    size="xs"
                                    variant="pill"
                                />
                            </div>
                            <UTable :data="visiblePeople" :columns="peopleColumns" :ui="{ td: 'py-2.5' }">
                                <template #name-cell="{ row }">
                                    <div class="flex items-center gap-3">
                                        <UAvatar :alt="row.original.name" size="sm" />
                                        <div class="min-w-0">
                                            <div class="font-medium text-highlighted">{{ row.original.name }}</div>
                                            <div class="text-xs text-muted">@{{ row.original.handle }}</div>
                                        </div>
                                    </div>
                                </template>
                                <template #email-cell="{ row }">
                                    <span class="font-mono text-xs" translate="no">{{ row.original.email }}</span>
                                </template>
                                <template #user-cell="{ row }">
                                    <div v-if="row.original.user" class="flex items-center gap-2">
                                        <UIcon name="i-lucide-user-check" class="size-4 text-success" />
                                        <span>{{ row.original.user.name }}</span>
                                        <span class="text-xs text-muted">{{ roles[row.original.user.role] }}</span>
                                    </div>
                                    <StatusBadge v-else tone="warn">Not matched</StatusBadge>
                                </template>
                                <template #empty>
                                    <p class="text-sm text-muted">
                                        {{
                                            peopleFilter === 'unmatched'
                                                ? 'Everyone in Slack is matched to a Waystation user.'
                                                : 'No Slack users match this filter.'
                                        }}
                                    </p>
                                </template>
                            </UTable>
                        </div>
                    </div>
                </SettingsSection>

                <SettingsSection title="Commands and actions" stacked>
                    <div class="grid grid-cols-1 gap-6 xl:grid-cols-2">
                        <div class="flex min-w-0 flex-col gap-4">
                            <div class="overflow-hidden rounded-md border border-default bg-default">
                                <h3
                                    class="border-b border-default px-4 py-2.5 font-mono text-sm font-medium text-highlighted"
                                    translate="no"
                                >
                                    {{ command.name }}
                                </h3>
                                <ul class="divide-y divide-default text-sm">
                                    <li
                                        v-for="example in command.examples"
                                        :key="example.input"
                                        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-2.5"
                                    >
                                        <span class="flex min-w-0 items-center gap-1">
                                            <code class="truncate font-mono text-xs" translate="no">
                                                {{ example.input }}
                                            </code>
                                            <CopyTextButton :value="example.input" label="Copy command" />
                                        </span>
                                        <span class="text-xs text-muted">{{ example.label }}</span>
                                    </li>
                                </ul>
                            </div>

                            <div class="overflow-hidden rounded-md border border-default bg-default">
                                <h3 class="border-b border-default px-4 py-2.5 text-sm font-medium text-highlighted">
                                    Message buttons
                                </h3>
                                <ul class="divide-y divide-default text-sm">
                                    <li
                                        v-for="action in actions"
                                        :key="action.key"
                                        class="flex items-start gap-3 px-4 py-3"
                                    >
                                        <UIcon :name="action.icon" class="mt-0.5 size-4 shrink-0 text-muted" />
                                        <div class="min-w-0 flex-1">
                                            <label :for="`action-${action.key}`" class="font-medium text-highlighted">
                                                {{ action.label }}
                                            </label>
                                            <div class="mt-1 flex flex-wrap gap-1.5">
                                                <UBadge
                                                    v-for="place in action.appears_on"
                                                    :key="place"
                                                    :label="place"
                                                    color="neutral"
                                                    variant="outline"
                                                    size="sm"
                                                />
                                            </div>
                                        </div>
                                        <USwitch
                                            :id="`action-${action.key}`"
                                            :model-value="actionStates[action.key]"
                                            @update:model-value="toggleAction(action, $event)"
                                        />
                                    </li>
                                </ul>
                            </div>
                        </div>

                        <div class="flex min-w-0 flex-col gap-4">
                            <div class="flex flex-col gap-2">
                                <h3 class="text-xs font-medium text-muted">Lookup reply</h3>
                                <MessageCard :message="lookupPreview" />
                            </div>
                            <div class="flex flex-col gap-2">
                                <h3 class="text-xs font-medium text-muted">New lead after someone claims it</h3>
                                <MessageCard :message="claimedPreview" />
                            </div>
                        </div>
                    </div>
                </SettingsSection>
            </template>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="ruleOpen"
        :title="editingId === null ? 'Add notification rule' : 'Edit notification rule'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="rule-form"
                :state="ruleForm"
                :validate="validateRule"
                class="flex flex-col gap-5"
                @submit="saveRule"
            >
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <UFormField label="Event" name="event" required>
                        <USelect
                            v-model="ruleForm.event"
                            :items="events"
                            value-key="value"
                            label-key="label"
                            placeholder="Choose an event…"
                            class="w-full"
                        />
                    </UFormField>
                    <UFormField label="Channel" name="channel" required>
                        <USelectMenu
                            v-model="ruleForm.channel"
                            :items="channelItems"
                            value-key="value"
                            placeholder="Choose a channel…"
                            class="w-full"
                        />
                    </UFormField>
                </div>
                <p class="-mt-3 text-xs text-muted">Private channels show up after you invite the Waystation app.</p>
                <div v-if="ruleForm.event" class="flex flex-col gap-2">
                    <h3 class="text-xs font-medium text-muted">Preview</h3>
                    <MessageCard :message="previews[ruleForm.event]" />
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton
                label="Send test"
                icon="i-lucide-send"
                color="neutral"
                variant="outline"
                class="me-auto"
                :disabled="!ruleForm.event || !ruleForm.channel"
                @click="sendTest(ruleForm.event as string, ruleForm.channel as string)"
            />
            <UButton label="Cancel" color="neutral" variant="ghost" @click="ruleOpen = false" />
            <UButton
                type="submit"
                form="rule-form"
                :label="editingId === null ? 'Add rule' : 'Save rule'"
                :loading="savingRule"
            />
        </template>
    </UModal>
</template>
