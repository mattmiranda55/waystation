<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, nextTick, onMounted, ref, useTemplateRef, watch } from 'vue';

import DripCanvas from '@/components/DripCanvas.vue';
import DripPathPreview, { type DripPath } from '@/components/DripPathPreview.vue';
import DripReadiness from '@/components/DripReadiness.vue';
import DripStatusBadge, { type DripStatus } from '@/components/DripStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import RuleGroups from '@/components/RuleGroups.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { useConfirm } from '@/lib/confirm';
import { delayUnits, startTypes, timing, type DelayUnit, type StartType } from '@/lib/drips';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import { useIsAdmin } from '@/lib/roles';
import { describeRules, keyed, plainGroups, type Field, type KeyedGroup, type Match, type Rules } from '@/lib/rules';

interface Email {
    id: number;
    delay_amount: number;
    delay_unit: DelayUnit;
    delay_minutes: number;
    subject: string;
    preheader: string;
    template_id: number | null;
    condition: Rules | null;
    variant_kind: 'email' | 'sections';
    variant_subject: string;
    variant_preheader: string;
    variant_template_id: number | null;
}

interface Template {
    id: number;
    name: string;
    has_unsubscribe_link: boolean;
}

const props = defineProps<{
    drip: {
        id: number;
        name: string;
        status: DripStatus;
        locked: boolean;
        list_id: number | null;
        start_type: StartType;
        date_field: string | null;
        send_time: string | null;
        stagger_groups: number;
        stagger_days: number;
        subscription_type_id: number | null;
        from_name: string;
        from_local: string;
        from_domain: string;
        reply_to: string;
        track_opens: boolean;
        track_clicks: boolean;
        started_at: string | null;
        updated_at: string;
        updated_by: { id: number; name: string } | null;
    };
    emails: Email[];
    problems: string[];
    enrollments: { active: number; finished: number; left: number };
    timezone: string;
    sendingDomains: { domain: string; verified: boolean }[];
    lists: { id: number; name: string; contacts: number }[];
    subscriptionTypes: { id: number; name: string }[];
    templates: Template[];
    dateFields: { key: string; label: string }[];
    fields: Field[];
    contactOptions?: { id: number; name: string; email: string }[];
    path?: DripPath | null;
}>();

const confirm = useConfirm();
const isAdmin = useIsAdmin();
const previewOpen = ref(false);

type View = 'canvas' | 'list' | 'settings';
const views = [
    { label: 'Canvas', value: 'canvas', icon: 'i-lucide-workflow' },
    { label: 'List', value: 'list', icon: 'i-lucide-list' },
    { label: 'Settings', value: 'settings', icon: 'i-lucide-settings' },
];
const view = ref<View>('canvas');
const canvas = useTemplateRef('canvas');

onMounted(() => {
    const remembered = localStorage.getItem('drip-editor-view');
    if (remembered === 'canvas' || remembered === 'list' || remembered === 'settings') {
        view.value = remembered;
    }
});

watch(view, async (value) => {
    localStorage.setItem('drip-editor-view', value);
    if (value === 'canvas') {
        // The canvas measures itself, which it can't do while hidden.
        await nextTick();
        canvas.value?.fit();
    }
});

function initialForm() {
    return {
        ...props.drip,
        list_id: props.drip.list_id || undefined,
        subscription_type_id: props.drip.subscription_type_id || undefined,
        date_field: props.drip.date_field || undefined,
        send_time: props.drip.send_time || '09:00',
    };
}

const form = ref(initialForm());
const errors = ref<Record<string, string>>({});
const saving = ref(false);

function payload() {
    const dated = form.value.start_type !== 'after_joining';
    return {
        name: form.value.name,
        list_id: form.value.list_id || null,
        start_type: form.value.start_type,
        date_field: dated ? form.value.date_field || null : null,
        send_time: dated ? form.value.send_time || null : null,
        stagger_groups: form.value.stagger_groups,
        stagger_days: form.value.stagger_days,
        subscription_type_id: form.value.subscription_type_id || null,
        from_name: form.value.from_name || null,
        from_local: form.value.from_local || null,
        from_domain: form.value.from_domain || null,
        reply_to: form.value.reply_to || null,
        track_opens: form.value.track_opens,
        track_clicks: form.value.track_clicks,
    };
}

const saved = ref(JSON.stringify(payload()));
const dirty = computed(() => JSON.stringify(payload()) !== saved.value);
const started = computed(() => props.drip.status !== 'draft');
const locked = computed(() => props.drip.locked);
const dated = computed(() => form.value.start_type !== 'after_joining');

const domainItems = computed(() =>
    props.sendingDomains.map((domain) => ({
        label: domain.verified ? domain.domain : `${domain.domain} (not verified)`,
        value: domain.domain,
        disabled: !domain.verified,
    })),
);
const listItems = computed(() =>
    props.lists.map((list) => ({ label: list.name, value: list.id, suffix: plural(list.contacts, 'contact') })),
);
const subscriptionItems = computed(() => props.subscriptionTypes.map((type) => ({ label: type.name, value: type.id })));
const templateItems = computed(() => props.templates.map((template) => ({ label: template.name, value: template.id })));
const fieldItems = computed(() => props.dateFields.map((field) => ({ label: field.label, value: field.key })));
const startTypeItems = (Object.keys(startTypes) as StartType[]).map((value) => ({
    value,
    label: startTypes[value].label,
}));
const list = computed(() => props.lists.find((item) => item.id === form.value.list_id));
const groupSize = computed(() =>
    list.value && form.value.stagger_groups > 1 ? Math.ceil(list.value.contacts / form.value.stagger_groups) : null,
);

const startText = computed(() => {
    const field = props.dateFields.find((item) => item.key === props.drip.date_field)?.label || 'a date field';
    const at = props.drip.send_time ? ` at ${props.drip.send_time}` : '';
    if (props.drip.start_type === 'on_date') {
        return `On each contact's ${field}${at}`;
    }
    if (props.drip.start_type === 'yearly') {
        return `Every year on ${field}${at}`;
    }
    const joined = props.lists.find((item) => item.id === props.drip.list_id);

    return joined ? `Joins ${joined.name}` : 'Joins the list';
});

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function validate(state: Partial<typeof form.value>): FormError[] {
    const problems: FormError[] = [];
    if (!state.name || state.name.trim() === '') {
        problems.push({ name: 'name', message: 'Give the drip campaign a name.' });
    }
    if (state.reply_to && !emailPattern.test(state.reply_to)) {
        problems.push({ name: 'reply_to', message: 'Enter a valid email address.' });
    }

    return problems;
}

function save() {
    const submitted = JSON.stringify(payload());
    router.patch(`/drip-campaigns/${props.drip.id}`, payload(), {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (response) => (errors.value = response),
        onSuccess: () => {
            errors.value = {};
            saved.value = submitted;
        },
    });
}

function discardChanges() {
    form.value = initialForm();
    saved.value = JSON.stringify(payload());
}

const emailOpen = ref(false);
const editing = ref<Email | null>(null);
const emailForm = ref(blankEmail());
const emailErrors = ref<Record<string, string>>({});
const emailSaving = ref(false);

function blankEmail(after: Email | null = props.emails[props.emails.length - 1] || null) {
    const email = {
        delay_amount: 0,
        delay_unit: 'days' as DelayUnit,
        before: false,
        subject: '',
        preheader: '',
        template_id: undefined as number | undefined,
        variant_kind: 'email' as Email['variant_kind'],
        variant_subject: '',
        variant_preheader: '',
        variant_template_id: undefined as number | undefined,
    };
    if (after) {
        const before = after.delay_minutes < 0;
        email.delay_amount = before ? after.delay_amount - 1 : after.delay_amount + 1;
        email.delay_unit = after.delay_unit;
        email.before = before && email.delay_amount > 0;
    }

    return email;
}

const variantKinds = [
    { value: 'email', label: 'A different email' },
    { value: 'sections', label: 'Their sections of the template' },
];
const wholeEmail = computed(() => hasCondition.value && emailForm.value.variant_kind === 'email');

function variantRows(email: Email) {
    if (email.variant_kind === 'sections') {
        const name = templateName(email.template_id);
        return [
            { label: 'Matches', color: 'primary' as const, subject: email.subject, detail: '{{#matches}}', name },
            { label: 'Default', color: 'neutral' as const, subject: email.subject, detail: '{{#default}}', name },
        ];
    }

    return [
        {
            label: 'Matches',
            color: 'primary' as const,
            subject: email.variant_subject,
            detail: null,
            name: templateName(email.variant_template_id),
        },
        {
            label: 'Default',
            color: 'neutral' as const,
            subject: email.subject,
            detail: null,
            name: templateName(email.template_id),
        },
    ];
}

const hasCondition = ref(false);
const conditionMatch = ref<Match>('all');
const conditionGroups = ref<KeyedGroup[]>([]);

function setCondition(rules: Rules | null) {
    hasCondition.value = rules !== null;
    conditionMatch.value = rules ? rules.match : 'all';
    conditionGroups.value = keyed(rules ? rules.groups : []);
}

function addCondition() {
    setCondition({
        match: 'all',
        groups: [{ match: 'all', conditions: [{ field: 'lifecycle_stage', operator: 'in', value: [] }] }],
    });
}

function addEmail(after: Email | null) {
    editing.value = null;
    emailForm.value = after ? blankEmail(after) : blankEmail();
    setCondition(null);
    emailErrors.value = {};
    emailOpen.value = true;
}

function editEmail(email: Email) {
    editing.value = email;
    emailForm.value = {
        delay_amount: email.delay_amount,
        delay_unit: email.delay_unit,
        before: email.delay_minutes < 0,
        subject: email.subject,
        preheader: email.preheader,
        template_id: email.template_id || undefined,
        variant_kind: email.variant_kind,
        variant_subject: email.variant_subject,
        variant_preheader: email.variant_preheader,
        variant_template_id: email.variant_template_id || undefined,
    };
    setCondition(email.condition);
    emailErrors.value = {};
    emailOpen.value = true;
}

function validateEmail(state: Partial<typeof emailForm.value>): FormError[] {
    const problems: FormError[] = [];
    if (state.delay_amount === undefined || state.delay_amount < 0) {
        problems.push({ name: 'delay_amount', message: 'Enter 0 or more.' });
    }
    if (!state.subject || state.subject.trim() === '') {
        problems.push({ name: 'subject', message: 'Add a subject line.' });
    }
    const whole = hasCondition.value && state.variant_kind === 'email';
    if (whole && (!state.variant_subject || state.variant_subject.trim() === '')) {
        problems.push({ name: 'variant_subject', message: 'Add a subject line.' });
    }

    return problems;
}

function saveEmail() {
    const data = {
        ...emailForm.value,
        template_id: emailForm.value.template_id || null,
        variant_template_id: emailForm.value.variant_template_id || null,
        condition: hasCondition.value
            ? { match: conditionMatch.value, groups: plainGroups(conditionGroups.value) }
            : null,
    };
    const options = {
        preserveScroll: true,
        onStart: () => (emailSaving.value = true),
        onFinish: () => (emailSaving.value = false),
        onError: (response: Record<string, string>) => (emailErrors.value = response),
        onSuccess: () => (emailOpen.value = false),
    };
    if (editing.value) {
        router.patch(`/drip-campaigns/${props.drip.id}/emails/${editing.value.id}`, data, options);
    } else {
        router.post(`/drip-campaigns/${props.drip.id}/emails`, data, options);
    }
}

async function removeEmail(email: Email, position: number) {
    const ok = await confirm({
        title: `Remove email ${position}?`,
        description: started.value
            ? 'Contacts who already got it keep it in their history. Nobody else will get it.'
            : 'The email is removed from this drip campaign.',
        confirmLabel: 'Remove email',
        color: 'error',
    });
    if (ok) {
        router.delete(`/drip-campaigns/${props.drip.id}/emails/${email.id}`, { preserveScroll: true });
    }
}

function templateName(id: number | null) {
    return props.templates.find((template) => template.id === id)?.name;
}

const ready = computed(() => props.problems.length === 0 && !dirty.value);
const startErrors = ref<Record<string, string>>({});

async function start() {
    const target = list.value;
    if (!target) {
        return;
    }
    const groups = props.drip.stagger_groups;
    const description =
        groups > 1
            ? `${plural(target.contacts, 'contact')} in ${target.name} are enrolled in ${groups} groups, ${plural(props.drip.stagger_days, 'day')} apart. People who join later are enrolled too.`
            : `${plural(target.contacts, 'contact')} in ${target.name} are enrolled now, and so is everyone who joins later.`;
    const ok = await confirm({
        title: `Start ${props.drip.name}?`,
        description,
        confirmLabel: 'Start drip campaign',
        color: 'primary',
    });
    if (ok) {
        router.post(
            `/drip-campaigns/${props.drip.id}/start`,
            {},
            { onError: (response) => (startErrors.value = response) },
        );
    }
}

async function destroy() {
    const ok = await confirm({
        title: `Delete ${props.drip.name}?`,
        description: "The draft and its emails are deleted. This can't be undone.",
        confirmLabel: 'Delete draft',
        color: 'error',
    });
    if (ok) {
        router.delete(`/drip-campaigns/${props.drip.id}`);
    }
}

function setLocked(value: boolean) {
    const url = `/drip-campaigns/${props.drip.id}/lock`;
    if (value) {
        router.post(url, {}, { preserveScroll: true });
    } else {
        router.delete(url, { preserveScroll: true });
    }
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="`Edit ${drip.name}`" />

    <PageHeader
        :title="form.name"
        :back="
            started
                ? { href: `/drip-campaigns/${drip.id}`, label: 'Report' }
                : { href: '/drip-campaigns', label: 'Drip campaigns' }
        "
    >
        <template #badges>
            <DripStatusBadge :status="drip.status" :locked="drip.locked" />
            <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Last saved {{ formatDateTime(drip.updated_at)
                }}<template v-if="drip.updated_by"> by {{ drip.updated_by.name }}</template>.
            </p>
        </template>
        <template #actions>
            <UButton
                v-if="!started"
                label="Delete draft"
                icon="i-lucide-trash-2"
                color="error"
                variant="ghost"
                @click="destroy"
            />
            <UButton
                :label="locked ? 'Unlock' : 'Lock'"
                :icon="locked ? 'i-lucide-lock-open' : 'i-lucide-lock'"
                color="neutral"
                variant="outline"
                :disabled="dirty"
                @click="setLocked(!locked)"
            />
            <UButton
                label="Discard changes"
                color="neutral"
                variant="ghost"
                :disabled="!dirty || saving"
                @click="discardChanges"
            />
            <UButton
                type="submit"
                form="drip-form"
                label="Save"
                color="neutral"
                variant="outline"
                :loading="saving"
                :disabled="!dirty || locked"
            />
        </template>
    </PageHeader>

    <UAlert
        v-if="locked"
        class="mb-6"
        color="info"
        variant="subtle"
        icon="i-lucide-lock"
        title="This drip campaign is locked"
        description="Unlock it to change its settings or emails."
    />

    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <UTabs v-model="view" :items="views" :content="false" class="w-fit" />
        <UButton
            label="Preview a contact"
            icon="i-lucide-user-search"
            color="neutral"
            variant="outline"
            @click="previewOpen = true"
        />
    </div>

    <div
        v-show="view === 'canvas'"
        class="relative h-[calc(100dvh-16rem)] min-h-[520px] overflow-hidden rounded-lg border border-default"
    >
        <DripCanvas
            ref="canvas"
            :emails="emails"
            :start-type="drip.start_type"
            :start="startText"
            :fields="fields"
            :templates="templates"
            :locked="locked"
            @edit="(email) => editEmail(email as Email)"
            @remove="(email, position) => removeEmail(email as Email, position)"
            @add="(after) => addEmail(after as Email | null)"
        />
        <div
            class="absolute top-3 right-3 flex items-center gap-2 rounded-md border border-default bg-default p-1.5 pl-3 shadow-sm"
        >
            <template v-if="started">
                <span class="text-sm text-highlighted tabular-nums">
                    {{ formatNumber(enrollments.active) }} in progress
                </span>
                <UButton
                    :to="`/drip-campaigns/${drip.id}`"
                    label="View report"
                    size="sm"
                    color="neutral"
                    variant="outline"
                />
            </template>
            <template v-else>
                <UPopover v-if="problems.length > 0 || dirty || startErrors.start" :content="{ align: 'end' }">
                    <UButton
                        :label="problems.length > 0 ? plural(problems.length, 'thing') + ' to fix' : 'Not ready'"
                        icon="i-lucide-circle-alert"
                        size="sm"
                        color="warning"
                        variant="ghost"
                    />
                    <template #content>
                        <ul class="flex w-72 flex-col gap-2 p-3 text-sm">
                            <li v-for="problem in problems" :key="problem" class="flex items-start gap-2">
                                <UIcon name="i-lucide-circle-alert" class="mt-0.5 size-4 shrink-0 text-warning" />
                                <span class="text-highlighted">{{ problem }}</span>
                            </li>
                            <li v-if="dirty" class="text-muted">Save your changes before starting.</li>
                            <li v-if="startErrors.start" class="text-error">{{ startErrors.start }}</li>
                        </ul>
                    </template>
                </UPopover>
                <span v-else class="flex items-center gap-1.5 text-sm text-highlighted">
                    <UIcon name="i-lucide-circle-check" class="size-4 text-success" />
                    Ready to start
                </span>
                <UButton label="Start drip campaign" size="sm" :disabled="!ready" @click="start" />
            </template>
        </div>
    </div>

    <div v-show="view !== 'canvas'" class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <div v-show="view === 'list'">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <div class="flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold text-highlighted">Emails</h2>
                        <UButton
                            label="Add email"
                            icon="i-lucide-plus"
                            size="sm"
                            color="neutral"
                            variant="outline"
                            :disabled="locked"
                            @click="addEmail(null)"
                        />
                    </div>
                </template>
                <ol v-if="emails.length > 0" class="divide-y divide-default">
                    <li v-for="(email, index) in emails" :key="email.id" class="px-4 py-3 sm:px-6">
                        <div class="flex items-center gap-4">
                            <span
                                class="flex size-7 shrink-0 items-center justify-center rounded-full bg-elevated text-xs font-semibold text-highlighted tabular-nums"
                            >
                                {{ index + 1 }}
                            </span>
                            <div class="min-w-0 flex-1">
                                <template v-if="email.condition">
                                    <div class="font-medium text-pretty text-highlighted">
                                        If {{ describeRules(email.condition, fields) }}
                                    </div>
                                    <div class="text-xs text-muted">
                                        {{
                                            timing(
                                                drip.start_type,
                                                email.delay_amount,
                                                email.delay_unit,
                                                email.delay_minutes,
                                            )
                                        }}
                                    </div>
                                </template>
                                <template v-else>
                                    <div class="truncate font-medium text-highlighted">{{ email.subject }}</div>
                                    <div class="text-xs text-muted">
                                        {{
                                            timing(
                                                drip.start_type,
                                                email.delay_amount,
                                                email.delay_unit,
                                                email.delay_minutes,
                                            )
                                        }}
                                        <template v-if="templateName(email.template_id)">
                                            · {{ templateName(email.template_id) }}
                                        </template>
                                        <span v-else class="text-warning"> · No template</span>
                                    </div>
                                </template>
                            </div>
                            <UButton
                                icon="i-lucide-pencil"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Edit email ${index + 1}`"
                                :disabled="locked"
                                @click="editEmail(email)"
                            />
                            <UButton
                                icon="i-lucide-trash-2"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Remove email ${index + 1}`"
                                :disabled="locked"
                                @click="removeEmail(email, index + 1)"
                            />
                        </div>
                        <ul
                            v-if="email.condition"
                            class="mt-2 ml-11 flex flex-col gap-2 border-l-2 border-default pl-3"
                        >
                            <li
                                v-for="variant in variantRows(email)"
                                :key="variant.label"
                                class="flex items-center gap-3"
                            >
                                <UBadge
                                    :label="variant.label"
                                    :color="variant.color"
                                    variant="subtle"
                                    size="sm"
                                    class="w-18 shrink-0 justify-center"
                                />
                                <div class="min-w-0">
                                    <div class="truncate text-sm text-highlighted">{{ variant.subject }}</div>
                                    <div class="text-xs text-muted">
                                        <template v-if="variant.name">
                                            {{ variant.name
                                            }}<span v-if="variant.detail" class="font-mono">
                                                · {{ variant.detail }}</span
                                            >
                                        </template>
                                        <span v-else class="text-warning">No template</span>
                                    </div>
                                </div>
                            </li>
                        </ul>
                    </li>
                </ol>
                <div v-else class="flex flex-col items-center gap-3 px-4 py-8">
                    <p class="text-sm text-muted">No emails yet.</p>
                    <UButton
                        label="Add email"
                        icon="i-lucide-plus"
                        size="sm"
                        :disabled="locked"
                        @click="addEmail(null)"
                    />
                </div>
            </UCard>
        </div>

        <UForm
            v-show="view === 'settings'"
            id="drip-form"
            :state="form"
            :validate="validate"
            :disabled="locked"
            class="flex flex-col gap-6"
            @submit="save"
        >
            <UCard :ui="{ body: 'grid grid-cols-1 gap-4 sm:grid-cols-2' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Details</h2>
                </template>
                <UFormField label="Drip campaign name" name="name" class="sm:col-span-2" :error="errors.name">
                    <UInput v-model="form.name" class="w-full" />
                </UFormField>
                <UFormField label="From name" name="from_name" :error="errors.from_name">
                    <UInput v-model="form.from_name" class="w-full" />
                </UFormField>
                <UFormField label="From address" name="from_local" :error="errors.from_local || errors.from_domain">
                    <UFieldGroup class="w-full">
                        <UInput
                            v-model="form.from_local"
                            class="w-28"
                            aria-label="Mailbox name"
                            autocomplete="off"
                            spellcheck="false"
                        />
                        <USelect
                            v-model="form.from_domain"
                            :items="domainItems"
                            class="min-w-0 flex-1"
                            icon="i-lucide-at-sign"
                            aria-label="Sending domain"
                        />
                    </UFieldGroup>
                </UFormField>
                <UFormField label="Reply-to" name="reply_to" class="sm:col-span-2" :error="errors.reply_to">
                    <UInput v-model="form.reply_to" type="email" class="w-full" autocomplete="off" spellcheck="false" />
                </UFormField>
            </UCard>

            <UCard :ui="{ body: 'grid grid-cols-1 gap-4 sm:grid-cols-2' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Audience</h2>
                </template>
                <UFormField
                    label="List"
                    name="list_id"
                    :error="errors.list_id"
                    :help="started ? 'The list can’t change once the drip campaign has started.' : undefined"
                >
                    <USelectMenu
                        v-model="form.list_id"
                        :items="listItems"
                        value-key="value"
                        class="w-full"
                        :disabled="started || locked"
                        :search-input="{ placeholder: 'Search static lists…' }"
                    />
                </UFormField>
                <UFormField label="Subscription type" name="subscription_type_id" :error="errors.subscription_type_id">
                    <USelect
                        v-model="form.subscription_type_id"
                        :items="subscriptionItems"
                        value-key="value"
                        class="w-full"
                    />
                </UFormField>
            </UCard>

            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Timing</h2>
                </template>
                <URadioGroup
                    v-model="form.start_type"
                    :items="startTypeItems"
                    value-key="value"
                    variant="card"
                    orientation="horizontal"
                    legend="Send emails"
                    :disabled="started || locked"
                    :ui="{ legend: 'sr-only' }"
                />
                <div v-if="dated" class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <UFormField label="Date field" name="date_field" :error="errors.date_field">
                        <USelect v-model="form.date_field" :items="fieldItems" value-key="value" class="w-full" />
                        <template v-if="dateFields.length === 0" #help>
                            <template v-if="isAdmin">
                                No contact date fields yet. Add one in
                                <Link href="/settings/fields" class="underline">Settings, Fields</Link>.
                            </template>
                            <template v-else>No contact date fields yet. Ask an admin to add one.</template>
                        </template>
                    </UFormField>
                    <UFormField label="Send time" name="send_time" :error="errors.send_time">
                        <div class="flex items-center gap-2">
                            <UInput v-model="form.send_time" type="time" class="w-36" />
                            <span class="text-xs text-muted">{{ timezone }}</span>
                        </div>
                    </UFormField>
                </div>
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <UFormField
                        label="Start groups"
                        name="stagger_groups"
                        :error="errors.stagger_groups"
                        :help="groupSize === null ? undefined : `Up to ${plural(groupSize, 'contact')} each`"
                    >
                        <UInputNumber
                            v-model="form.stagger_groups"
                            :min="1"
                            :max="12"
                            :disabled="started || locked"
                            class="w-32"
                        />
                    </UFormField>
                    <UFormField
                        v-if="form.stagger_groups > 1"
                        label="Days between groups"
                        name="stagger_days"
                        :error="errors.stagger_days"
                    >
                        <UInputNumber
                            v-model="form.stagger_days"
                            :min="1"
                            :max="60"
                            :disabled="started || locked"
                            class="w-32"
                        />
                    </UFormField>
                </div>
            </UCard>

            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Tracking</h2>
                </template>
                <USwitch v-model="form.track_opens" label="Track opens" />
                <USwitch v-model="form.track_clicks" label="Track clicks" />
            </UCard>
        </UForm>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-4">
            <DripReadiness
                :drip-id="drip.id"
                :started="started"
                :active="enrollments.active"
                :list="list"
                :problems="problems"
                :dirty="dirty"
                :ready="ready"
                :start-error="startErrors.start"
                @start="start"
            />
        </aside>
    </div>

    <UModal
        v-model:open="emailOpen"
        :title="editing ? 'Edit email' : 'Add email'"
        :ui="{ content: hasCondition ? 'sm:max-w-3xl' : undefined, footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="email-form"
                :state="emailForm"
                :validate="validateEmail"
                class="flex flex-col gap-4"
                @submit="saveEmail"
            >
                <UFormField label="Send" name="delay_amount" :error="emailErrors.delay_amount">
                    <div class="flex gap-2">
                        <UInputNumber v-model="emailForm.delay_amount" :min="0" class="w-28" aria-label="Amount" />
                        <USelect
                            v-model="emailForm.delay_unit"
                            :items="delayUnits"
                            value-key="value"
                            class="w-32"
                            aria-label="Unit"
                        />
                        <USelect
                            v-if="dated"
                            v-model="emailForm.before"
                            :items="[
                                { label: 'after the date', value: false },
                                { label: 'before the date', value: true },
                            ]"
                            value-key="value"
                            class="flex-1"
                            aria-label="Before or after the date"
                        />
                        <span v-else class="self-center text-sm text-muted">after joining</span>
                    </div>
                </UFormField>
                <template v-if="hasCondition">
                    <div class="flex items-center justify-between gap-3">
                        <h3 class="text-sm font-semibold text-highlighted">Condition</h3>
                        <UButton
                            label="Remove condition"
                            icon="i-lucide-x"
                            color="neutral"
                            variant="ghost"
                            size="sm"
                            @click="setCondition(null)"
                        />
                    </div>
                    <RuleGroups
                        v-model:match="conditionMatch"
                        v-model:groups="conditionGroups"
                        :fields="fields"
                        :errors="emailErrors"
                        error-prefix="condition."
                        empty-text="No conditions yet."
                    />
                    <p v-if="emailErrors.condition" class="text-sm text-error">{{ emailErrors.condition }}</p>

                    <URadioGroup
                        v-model="emailForm.variant_kind"
                        :items="variantKinds"
                        value-key="value"
                        variant="card"
                        orientation="horizontal"
                        legend="Contacts who match get"
                        :ui="{ legend: 'mb-2 text-sm font-medium text-highlighted' }"
                    />
                    <p v-if="emailErrors.variant_kind" class="text-sm text-error">{{ emailErrors.variant_kind }}</p>

                    <div v-if="wholeEmail" class="flex flex-col gap-4 rounded-md border border-default p-4">
                        <UBadge label="Matches" color="primary" variant="subtle" size="sm" class="self-start" />
                        <UFormField label="Subject" name="variant_subject" :error="emailErrors.variant_subject">
                            <UInput v-model="emailForm.variant_subject" class="w-full" />
                        </UFormField>
                        <UFormField label="Preheader" name="variant_preheader" :error="emailErrors.variant_preheader">
                            <UInput v-model="emailForm.variant_preheader" class="w-full" />
                        </UFormField>
                        <UFormField
                            label="Template"
                            name="variant_template_id"
                            :error="emailErrors.variant_template_id"
                        >
                            <USelect
                                v-model="emailForm.variant_template_id"
                                :items="templateItems"
                                value-key="value"
                                class="w-full"
                            />
                        </UFormField>
                    </div>
                </template>

                <div :class="wholeEmail ? 'flex flex-col gap-4 rounded-md border border-default p-4' : 'contents'">
                    <UBadge
                        v-if="wholeEmail"
                        label="Default"
                        color="neutral"
                        variant="subtle"
                        size="sm"
                        class="self-start"
                    />
                    <UFormField label="Subject" name="subject" :error="emailErrors.subject">
                        <UInput v-model="emailForm.subject" class="w-full" />
                    </UFormField>
                    <UFormField label="Preheader" name="preheader" :error="emailErrors.preheader">
                        <UInput v-model="emailForm.preheader" class="w-full" />
                    </UFormField>
                    <UFormField label="Template" name="template_id" :error="emailErrors.template_id">
                        <USelect
                            v-model="emailForm.template_id"
                            :items="templateItems"
                            value-key="value"
                            class="w-full"
                        />
                    </UFormField>
                </div>

                <UButton
                    v-if="!hasCondition"
                    label="Add condition"
                    icon="i-lucide-git-branch"
                    color="neutral"
                    variant="outline"
                    size="sm"
                    class="self-start"
                    @click="addCondition"
                />
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="emailOpen = false" />
            <UButton
                type="submit"
                form="email-form"
                :label="editing ? 'Save email' : 'Add email'"
                :loading="emailSaving"
            />
        </template>
    </UModal>

    <DripPathPreview
        v-model:open="previewOpen"
        :options="contactOptions"
        :path="path"
        :list-name="list?.name"
        :drip-id="drip.id"
        :dirty="dirty"
    />
</template>
