<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { createReusableTemplate } from '@vueuse/core';
import { computed, ref, useTemplateRef } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import CopyTextButton from '@/components/CopyTextButton.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, plural } from '@/lib/format';
import type { Role } from '@/types';

interface Message {
    title: string;
    text: string | null;
    fields: { label: string; value: string }[];
    actions: { label: string; primary: boolean }[];
    context: string | null;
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
    channel_name: string;
    active: boolean;
    last_posted_at: string | null;
}

interface Person {
    slack_id: string;
    name: string;
    handle: string;
    email: string | null;
    user: { id: number; name: string; role: Role } | null;
}

const props = defineProps<{
    connected: boolean;
    problem: string | null;
    workspace: { name: string; domain: string; app_id: string } | null;
    setup: { manifest: string; slack_url: string };
    channels: Channel[];
    events: { value: string; label: string }[];
    rules: Rule[];
    people: Person[];
    command: string;
    actions: { key: string; label: string; icon: string; appears_on: string[]; enabled: boolean }[];
}>();

const [DefineMessage, MessageCard] = createReusableTemplate<{ message: Message }>();

const confirm = useConfirm();
const visit = { preserveScroll: true };

const envLines = 'SLACK_BOT_TOKEN=\nSLACK_SIGNING_SECRET=';

const previews: Record<string, Message> = {
    'lead.created': {
        title: 'New lead: Hannah Fischer at Contoso',
        text: null,
        fields: [
            { label: 'Email', value: 'h.fischer@contoso.com' },
            { label: 'Source', value: 'Demo request form' },
            { label: 'Job title', value: 'Head of Supply Chain' },
            { label: 'Owner', value: 'Unassigned' },
        ],
        actions: [
            { label: 'Claim', primary: true },
            { label: 'Assign to…', primary: false },
            { label: 'Open in Waystation', primary: false },
        ],
        context: 'Routed by Inbound demo requests',
    },
    'lead.assigned': {
        title: 'Hannah Fischer was assigned to Ana Costa',
        text: null,
        fields: [
            { label: 'Company', value: 'Contoso' },
            { label: 'Source', value: 'Demo request form' },
            { label: 'Assigned by', value: 'Inbound demo requests' },
        ],
        actions: [
            { label: 'Reassign to…', primary: false },
            { label: 'Open in Waystation', primary: false },
        ],
        context: null,
    },
    'reply.received': {
        title: 'Javier Alvarez replied to Renewal check-in, 60 days out',
        text: 'Hi Priya, before we renew we need written confirmation that our data stays in the EU. Can you send the hosting details?',
        fields: [
            { label: 'Company', value: 'Northwind' },
            { label: 'Owner', value: 'Priya Shah' },
        ],
        actions: [
            { label: 'Enroll in sequence…', primary: false },
            { label: 'Open in Waystation', primary: false },
        ],
        context: 'Unenrolled from the sequence after the reply',
    },
    'broadcast.sent': {
        title: 'Q4 product update was sent',
        text: null,
        fields: [
            { label: 'Sent to', value: 'Product updates subscribers' },
            { label: 'Recipients', value: '18,402' },
            { label: 'Skipped', value: '611 suppressed or opted out' },
            { label: 'Sent by', value: 'Daniel Weber' },
        ],
        actions: [{ label: 'View report', primary: false }],
        context: null,
    },
    'suppression.added': {
        title: 'j.alvarez@northwind.io was suppressed',
        text: '550 5.1.1 The email account that you tried to reach does not exist',
        fields: [
            { label: 'Reason', value: 'Hard bounce' },
            { label: 'Source', value: 'Delivery report' },
            { label: 'Contact', value: 'Javier Alvarez, Northwind' },
        ],
        actions: [{ label: 'View suppression', primary: false }],
        context: null,
    },
    'task.overdue': {
        title: 'Overdue: Call about EU data residency',
        text: null,
        fields: [
            { label: 'Contact', value: 'Javier Alvarez, Northwind' },
            { label: 'Assignee', value: 'Priya Shah' },
            { label: 'Due', value: 'Dec 4, 15:00' },
        ],
        actions: [
            { label: 'Complete task', primary: true },
            { label: 'Open in Waystation', primary: false },
        ],
        context: null,
    },
};

const lookupPreview: Message = {
    title: 'Javier Alvarez',
    text: 'VP Operations at Northwind. j.alvarez@northwind.io',
    fields: [
        { label: 'Lifecycle stage', value: 'Opportunity' },
        { label: 'Owner', value: 'Priya Shah' },
        { label: 'Sequence', value: 'None active' },
        { label: 'Email', value: 'Suppressed, hard bounce' },
    ],
    actions: [
        { label: 'Assign to…', primary: false },
        { label: 'Enroll in sequence…', primary: false },
        { label: 'Open in Waystation', primary: false },
    ],
    context: 'Last activity: Clicked a link in Q4 product update, Dec 4 14:02',
};

const claimedPreview: Message = {
    title: 'New lead: Hannah Fischer at Contoso',
    text: null,
    fields: [
        { label: 'Email', value: 'h.fischer@contoso.com' },
        { label: 'Source', value: 'Demo request form' },
        { label: 'Job title', value: 'Head of Supply Chain' },
        { label: 'Owner', value: 'Ana Costa' },
    ],
    actions: [{ label: 'Open in Waystation', primary: false }],
    context: 'Claimed by Ana Costa at 16:43',
};

const examples = computed(() => [
    { input: `${props.command} j.alvarez@northwind.io`, label: 'Contact by email' },
    { input: `${props.command} Javier Alvarez`, label: 'Contact by name' },
    { input: `${props.command} northwind.io`, label: 'Company by domain or name' },
]);

const channelItems = computed(() =>
    props.channels.map((channel) => ({
        value: channel.id,
        label: channel.name,
        icon: channel.private ? 'i-lucide-lock' : 'i-lucide-hash',
    })),
);

function isPrivate(rule: Rule) {
    return props.channels.some((channel) => channel.id === rule.channel && channel.private);
}

function eventLabel(value: string) {
    return (props.events.find((event) => event.value === value) as { label: string }).label;
}

function toggleRule(rule: Rule) {
    const url = `/settings/slack/rules/${rule.id}/pause`;
    if (rule.active) {
        router.post(url, {}, visit);
    } else {
        router.delete(url, visit);
    }
}

const testing = ref(false);

function sendTest(event: string, channel: string) {
    router.post(
        '/settings/slack/test',
        { event, channel },
        { ...visit, onStart: () => (testing.value = true), onFinish: () => (testing.value = false) },
    );
}

async function removeRule(rule: Rule) {
    const approved = await confirm({
        title: 'Remove this rule?',
        description: `${eventLabel(rule.event)} stops posting to #${rule.channel_name}.`,
        confirmLabel: 'Remove rule',
    });
    if (approved) {
        router.delete(`/settings/slack/rules/${rule.id}`, visit);
    }
}

const ruleOpen = ref(false);
const savingRule = ref(false);
const editingId = ref<number | null>(null);
const ruleForm = ref<{ event: string | undefined; channel: string | undefined }>({
    event: undefined,
    channel: undefined,
});
const ruleFormRef = useTemplateRef('ruleFormRef');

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

    return errors;
}

function saveRule() {
    const options = {
        ...visit,
        onStart: () => (savingRule.value = true),
        onFinish: () => (savingRule.value = false),
        onSuccess: () => (ruleOpen.value = false),
        onError: (errors: Record<string, string>) =>
            ruleFormRef.value?.setErrors(Object.entries(errors).map(([name, message]) => ({ name, message }))),
    };
    if (editingId.value === null) {
        router.post('/settings/slack/rules', ruleForm.value, options);
    } else {
        router.patch(`/settings/slack/rules/${editingId.value}`, ruleForm.value, options);
    }
}

const peopleFilter = ref('all');
const peopleTabs = [
    { label: 'All', value: 'all' },
    { label: 'Matched', value: 'matched' },
    { label: 'Not matched', value: 'unmatched' },
];
const unmatchedCount = computed(() => props.people.filter((person) => !person.user).length);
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
    router.post(
        '/settings/slack/people',
        {},
        { ...visit, onStart: () => (refreshing.value = true), onFinish: () => (refreshing.value = false) },
    );
}

function toggleAction(key: string, enabled: boolean) {
    router.patch('/settings/slack/buttons', { key, enabled }, visit);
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
                <div v-if="workspace" class="rounded-md border border-default bg-default">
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
                        <div class="min-w-0">
                            <dt class="text-xs text-muted">Slack app ID</dt>
                            <dd class="mt-0.5 flex items-center gap-1">
                                <span class="truncate font-mono text-xs" translate="no">{{ workspace.app_id }}</span>
                                <CopyTextButton :value="workspace.app_id" label="Copy app ID" />
                            </dd>
                        </div>
                    </dl>
                </div>

                <UAlert
                    v-else-if="problem"
                    color="error"
                    variant="subtle"
                    icon="i-lucide-circle-alert"
                    :title="`Slack refused the bot token: ${problem}`"
                    description="Check SLACK_BOT_TOKEN in .env, then restart Waystation."
                />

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
                        <div class="flex min-w-0 flex-1 flex-col gap-1">
                            <h3 class="text-sm font-medium text-highlighted">Install the app in your workspace</h3>
                            <p class="text-xs text-muted">Under Install App in your Slack app.</p>
                        </div>
                    </li>
                    <li class="flex gap-3 p-4">
                        <span
                            class="grid size-6 shrink-0 place-items-center rounded-full bg-elevated text-xs font-semibold text-highlighted"
                        >
                            3
                        </span>
                        <div class="flex min-w-0 flex-1 flex-col gap-3">
                            <h3 class="text-sm font-medium text-highlighted">
                                Add the bot token and signing secret to .env, then restart Waystation
                            </h3>
                            <div class="relative">
                                <pre class="rounded-md bg-elevated/60 p-3 pr-10 font-mono text-xs" translate="no">{{
                                    envLines
                                }}</pre>
                                <CopyTextButton
                                    :value="envLines"
                                    label="Copy keys"
                                    class="absolute top-1.5 right-1.5"
                                />
                            </div>
                            <p class="text-xs text-muted">
                                The bot token is under Install App. The signing secret is under Basic Information.
                            </p>
                        </div>
                    </li>
                </ol>
            </SettingsSection>

            <template v-if="workspace">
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
                                :aria-label="`Post ${eventLabel(rule.event)} to #${rule.channel_name}`"
                                class="mt-0.5"
                                @update:model-value="toggleRule(rule)"
                            />
                            <div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:items-center sm:gap-4">
                                <div class="min-w-0 flex-1">
                                    <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                                        <span class="font-medium text-highlighted">{{ eventLabel(rule.event) }}</span>
                                        <UIcon name="i-lucide-arrow-right" class="size-3.5 text-muted" />
                                        <span class="inline-flex items-center gap-1 font-mono text-xs" translate="no">
                                            <UIcon
                                                :name="isPrivate(rule) ? 'i-lucide-lock' : 'i-lucide-hash'"
                                                class="size-3.5 text-muted"
                                            />
                                            {{ rule.channel_name }}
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
                                        :disabled="testing"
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
                                    <span v-if="row.original.email" class="font-mono text-xs" translate="no">
                                        {{ row.original.email }}
                                    </span>
                                    <span v-else class="text-muted">None</span>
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
                                            !people.length
                                                ? 'No people yet. Refresh from Slack to list the workspace.'
                                                : peopleFilter === 'unmatched'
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
                                    {{ command }}
                                </h3>
                                <ul class="divide-y divide-default text-sm">
                                    <li
                                        v-for="example in examples"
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
                                            :model-value="action.enabled"
                                            @update:model-value="toggleAction(action.key, $event)"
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
                ref="ruleFormRef"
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
                :loading="testing"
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
