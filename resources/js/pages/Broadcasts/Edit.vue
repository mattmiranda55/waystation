<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { DateFormatter, Time, toCalendarDateTime, today } from '@internationalized/date';
import { Head, router } from '@inertiajs/vue3';
import { computed, ref, shallowRef } from 'vue';

import BroadcastStatusBadge, { type BroadcastStatus } from '@/components/BroadcastStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { formatDateTime, formatNumber, plural } from '@/lib/format';

interface Audience {
    key: string;
    type: 'list' | 'segment';
    id: number;
    name: string;
    contacts: number;
    suppressed: number;
    opted_out: Record<string, number>;
}

interface Template {
    id: number;
    name: string;
    has_unsubscribe_link: boolean;
    html: string;
}

const props = defineProps<{
    broadcast: {
        id: number;
        name: string;
        status: BroadcastStatus;
        from_name: string;
        from_local: string;
        from_domain: string;
        reply_to: string;
        subject: string;
        preheader: string;
        audience_key: string;
        subscription_type_id: number | null;
        template_id: number | null;
        track_opens: boolean;
        track_clicks: boolean;
        scheduled_at: string | null;
        last_test_sent_at: string | null;
        updated_at: string;
        updated_by: { id: number; name: string } | null;
    };
    timezone: string;
    sendingDomains: { domain: string; verified: boolean }[];
    audiences: Audience[];
    subscriptionTypes: { id: number; name: string; description: string | null }[];
    templates: Template[];
    testRecipients: string[];
}>();

function initialForm() {
    return {
        ...props.broadcast,
        subscription_type_id: props.broadcast.subscription_type_id || undefined,
        template_id: props.broadcast.template_id || undefined,
    };
}

const form = ref(initialForm());
const delivery = ref<'now' | 'later'>('later');
const sendDate = shallowRef(today(props.timezone).add({ days: 1 }));
const sendTime = shallowRef(new Time(10, 0));
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const sending = ref(false);
const testOpen = ref(false);
const testRecipients = ref([...props.testRecipients]);
const reviewOpen = ref(false);

function snapshot() {
    return JSON.stringify(payload());
}

const saved = ref(snapshot());
const dirty = computed(() => snapshot() !== saved.value);

const domainItems = computed(() =>
    props.sendingDomains.map((domain) => ({
        label: domain.verified ? domain.domain : `${domain.domain} (not verified)`,
        value: domain.domain,
        disabled: !domain.verified,
    })),
);

const audienceItems = computed(() => [
    [{ type: 'label' as const, label: 'Static lists', value: 'lists' }, ...audienceOptions('list')],
    [{ type: 'label' as const, label: 'Segments', value: 'segments' }, ...audienceOptions('segment')],
]);

function audienceOptions(type: Audience['type']) {
    return props.audiences
        .filter((audience) => audience.type === type)
        .map((audience) => ({
            label: audience.name,
            value: audience.key,
            icon: type === 'list' ? 'i-lucide-list' : 'i-lucide-filter',
        }));
}

const subscriptionItems = computed(() =>
    props.subscriptionTypes.map((type) => ({
        label: type.name,
        value: type.id,
        description: type.description || undefined,
    })),
);

const templateItems = computed(() => props.templates.map((template) => ({ label: template.name, value: template.id })));

const audience = computed(() => props.audiences.find((item) => item.key === form.value.audience_key));
const subscriptionType = computed(() =>
    props.subscriptionTypes.find((type) => type.id === form.value.subscription_type_id),
);
const template = computed(() => props.templates.find((item) => item.id === form.value.template_id));
const fromDomain = computed(() => props.sendingDomains.find((domain) => domain.domain === form.value.from_domain));
const optedOut = computed(() =>
    audience.value && form.value.subscription_type_id ? audience.value.opted_out[form.value.subscription_type_id] : 0,
);
const recipients = computed(() => {
    if (!audience.value) {
        return 0;
    }

    return audience.value.contacts - audience.value.suppressed - optedOut.value;
});

const tested = computed(() => {
    const draft = form.value;
    const original = props.broadcast;
    return (
        original.last_test_sent_at !== null &&
        draft.template_id === original.template_id &&
        draft.subject === original.subject &&
        draft.preheader === original.preheader &&
        draft.from_name === original.from_name &&
        draft.from_local === original.from_local &&
        draft.from_domain === original.from_domain &&
        draft.reply_to === original.reply_to &&
        draft.track_opens === original.track_opens &&
        draft.track_clicks === original.track_clicks
    );
});

const checklist = computed(() => [
    { label: 'Sending domain verified', ok: fromDomain.value?.verified === true },
    { label: 'Subject and preheader set', ok: form.value.subject.trim() !== '' && form.value.preheader.trim() !== '' },
    { label: 'Audience has recipients', ok: recipients.value > 0 },
    { label: 'Subscription type chosen', ok: subscriptionType.value !== undefined },
    { label: 'Template has an unsubscribe link', ok: template.value?.has_unsubscribe_link === true },
    { label: 'Current email tested', ok: tested.value },
]);
const ready = computed(() => checklist.value.every((item) => item.ok));

const deliveryItems = [
    { value: 'now', label: 'Send now' },
    { value: 'later', label: 'Schedule for later' },
];

const sendLabel = computed(() => (delivery.value === 'now' ? 'Review and send' : 'Review and schedule'));

const scheduleFormat = computed(
    () => new DateFormatter('en-US', { dateStyle: 'medium', timeStyle: 'short', timeZone: props.timezone }),
);
const scheduleLabel = computed(() =>
    scheduleFormat.value.format(toCalendarDateTime(sendDate.value, sendTime.value).toDate(props.timezone)),
);

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const invalidTestRecipients = computed(() => testRecipients.value.filter((email) => !emailPattern.test(email)));

function validate(state: Partial<typeof form.value>): FormError[] {
    const errors: FormError[] = [];
    if (!state.name || state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Give the broadcast a name.' });
    }
    if (!state.subject || state.subject.trim() === '') {
        errors.push({ name: 'subject', message: 'Add a subject line.' });
    }
    if (state.reply_to && !emailPattern.test(state.reply_to)) {
        errors.push({ name: 'reply_to', message: 'Enter a valid email address.' });
    }

    return errors;
}

function validateTest(): FormError[] {
    if (testRecipients.value.length === 0) {
        return [{ name: 'recipients', message: 'Add at least one address.' }];
    }
    if (invalidTestRecipients.value.length > 0) {
        return [{ name: 'recipients', message: `Check ${invalidTestRecipients.value.join(', ')}.` }];
    }

    return [];
}

function payload() {
    return {
        name: form.value.name,
        from_name: form.value.from_name || null,
        from_local: form.value.from_local || null,
        from_domain: form.value.from_domain || null,
        reply_to: form.value.reply_to || null,
        subject: form.value.subject || null,
        preheader: form.value.preheader || null,
        audience_key: form.value.audience_key || null,
        subscription_type_id: form.value.subscription_type_id || null,
        template_id: form.value.template_id || null,
        track_opens: form.value.track_opens,
        track_clicks: form.value.track_clicks,
    };
}

// Saves the draft, then runs next, so tests and sends always use what's on screen.
function save(next?: () => void) {
    const submitted = snapshot();
    router.patch(`/broadcasts/${props.broadcast.id}`, payload(), {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (response) => (errors.value = response),
        onSuccess: () => {
            errors.value = {};
            saved.value = submitted;
            if (!dirty.value) {
                next?.();
            }
        },
    });
}

function saveDraft() {
    save();
}

function discardChanges() {
    form.value = initialForm();
    saved.value = snapshot();
}

function sendTest() {
    save(() =>
        router.post(
            `/broadcasts/${props.broadcast.id}/test`,
            { recipients: testRecipients.value },
            {
                preserveScroll: true,
                onStart: () => (sending.value = true),
                onFinish: () => (sending.value = false),
                onError: (response) => (errors.value = response),
                onSuccess: () => {
                    testOpen.value = false;
                },
            },
        ),
    );
}

const testError = computed(() => {
    const key = Object.keys(errors.value).find((name) => name.startsWith('recipients'));
    if (!key) {
        return undefined;
    }

    return errors.value[key];
});

function confirmSend() {
    const sendAt =
        delivery.value === 'later'
            ? toCalendarDateTime(sendDate.value, sendTime.value).toDate(props.timezone).toISOString()
            : null;

    save(() =>
        router.post(
            `/broadcasts/${props.broadcast.id}/schedule`,
            { send_at: sendAt },
            {
                onStart: () => (sending.value = true),
                onFinish: () => (sending.value = false),
                onError: (response) => (errors.value = response),
            },
        ),
    );
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="`Edit ${broadcast.name}`" />

    <PageHeader :title="form.name" :back="{ href: '/broadcasts', label: 'Broadcasts' }">
        <template #badges>
            <BroadcastStatusBadge :status="broadcast.status" />
            <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Last saved {{ formatDateTime(broadcast.updated_at)
                }}<template v-if="broadcast.updated_by"> by {{ broadcast.updated_by.name }}</template>.
            </p>
        </template>
        <template #actions>
            <UButton
                label="Send test"
                icon="i-lucide-send"
                color="neutral"
                variant="outline"
                @click="testOpen = true"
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
                form="broadcast-form"
                label="Save draft"
                color="neutral"
                variant="outline"
                :loading="saving"
                :disabled="!dirty"
            />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <UForm id="broadcast-form" :state="form" :validate="validate" class="flex flex-col gap-6" @submit="saveDraft">
            <UCard :ui="{ body: 'grid grid-cols-1 gap-4 sm:grid-cols-2' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Details</h2>
                </template>
                <UFormField label="Broadcast name" name="name" class="sm:col-span-2" :error="errors.name">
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
                <UFormField
                    label="Subject"
                    name="subject"
                    class="sm:col-span-2"
                    :hint="`${form.subject.length} characters`"
                >
                    <UInput v-model="form.subject" class="w-full" />
                </UFormField>
                <UFormField
                    label="Preheader"
                    name="preheader"
                    class="sm:col-span-2"
                    :hint="`${form.preheader.length} characters`"
                >
                    <UInput v-model="form.preheader" class="w-full" />
                </UFormField>
            </UCard>

            <UCard>
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Audience</h2>
                </template>
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <UFormField label="Send to" name="audience_key" :error="errors.audience_key">
                        <USelectMenu
                            v-model="form.audience_key"
                            :items="audienceItems"
                            value-key="value"
                            class="w-full"
                            :search-input="{ placeholder: 'Search lists and segments…' }"
                        />
                    </UFormField>
                    <UFormField
                        label="Subscription type"
                        name="subscription_type_id"
                        :error="errors.subscription_type_id"
                    >
                        <USelect
                            v-model="form.subscription_type_id"
                            :items="subscriptionItems"
                            value-key="value"
                            class="w-full"
                        />
                    </UFormField>
                </div>
                <dl
                    v-if="audience"
                    class="mt-5 grid grid-cols-3 gap-px overflow-hidden rounded-md border border-default bg-(--ui-border)"
                >
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">In {{ audience.type === 'list' ? 'list' : 'segment' }}</dt>
                        <dd class="mt-1 font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(audience.contacts) }}
                        </dd>
                    </div>
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">Suppressed</dt>
                        <dd class="mt-1 font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(audience.suppressed) }}
                        </dd>
                    </div>
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">
                            {{ subscriptionType ? `Excluded from ${subscriptionType.name}` : 'Excluded' }}
                        </dt>
                        <dd class="mt-1 font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(optedOut) }}
                        </dd>
                    </div>
                </dl>
                <p v-if="audience?.type === 'segment'" class="mt-3 text-xs text-muted">
                    Segment membership is recalculated right before the send starts, so this number can change.
                </p>
            </UCard>

            <UCard>
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Content</h2>
                </template>
                <div class="flex flex-wrap items-end gap-3">
                    <UFormField label="Template" name="template_id" class="min-w-64 flex-1" :error="errors.template_id">
                        <USelect v-model="form.template_id" :items="templateItems" value-key="value" class="w-full" />
                    </UFormField>
                    <UButton
                        v-if="template"
                        :to="`/templates/${form.template_id}/edit`"
                        label="Edit template"
                        icon="i-lucide-pencil"
                        color="neutral"
                        variant="outline"
                    />
                </div>
                <UAlert
                    v-if="template && !template.has_unsubscribe_link"
                    class="mt-4"
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="This template has no unsubscribe link"
                    description="Add an unsubscribe link to the template. Broadcasts can't send without one."
                />
                <div class="mt-4 overflow-hidden rounded-md border border-default bg-elevated/60 p-3">
                    <iframe
                        v-if="template"
                        :srcdoc="template.html"
                        title="Template preview"
                        sandbox=""
                        class="h-[440px] w-full rounded bg-white"
                    />
                    <div v-else class="flex h-[440px] items-center justify-center text-sm text-muted">
                        Choose a template to preview it.
                    </div>
                </div>
            </UCard>

            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Tracking</h2>
                </template>
                <USwitch v-model="form.track_opens" label="Track opens" />
                <USwitch v-model="form.track_clicks" label="Track clicks" />
            </UCard>

            <UCard>
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Delivery</h2>
                </template>
                <p class="mb-3 text-sm text-muted">Saving a draft doesn’t set a delivery time.</p>
                <URadioGroup
                    v-model="delivery"
                    :items="deliveryItems"
                    value-key="value"
                    variant="card"
                    orientation="horizontal"
                    legend="When to send"
                    :ui="{ legend: 'sr-only' }"
                />
                <div v-if="delivery === 'later'" class="mt-4 flex flex-wrap items-end gap-3">
                    <UFormField label="Date" name="send_date">
                        <UInputDate v-model="sendDate" />
                    </UFormField>
                    <UFormField label="Time" name="send_time">
                        <UInputTime v-model="sendTime" />
                    </UFormField>
                    <p class="pb-2 text-sm text-muted">
                        <UIcon name="i-lucide-globe" class="mr-1 inline size-3.5 align-[-2px]" />
                        {{ timezone }}, the install timezone
                    </p>
                </div>
            </UCard>
        </UForm>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-4">
            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <div>
                    <div class="text-xs text-muted">Will receive</div>
                    <div class="text-3xl font-semibold text-highlighted tabular-nums">
                        {{ formatNumber(recipients) }}
                    </div>
                    <div v-if="audience" class="text-xs text-muted">contacts in {{ audience.name }}</div>
                    <div v-else class="text-xs text-muted">Choose an audience.</div>
                </div>
                <dl class="flex flex-col gap-2.5 text-sm">
                    <div>
                        <dt class="text-xs text-muted">From</dt>
                        <dd class="truncate text-highlighted">
                            {{ form.from_name }} &lt;{{ form.from_local }}@{{ form.from_domain }}&gt;
                        </dd>
                    </div>
                    <div>
                        <dt class="text-xs text-muted">Subject</dt>
                        <dd class="text-highlighted">{{ form.subject }}</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-muted">Sent under</dt>
                        <dd v-if="subscriptionType" class="text-highlighted">{{ subscriptionType.name }}</dd>
                        <dd v-else class="text-muted">No subscription type</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-muted">Delivery</dt>
                        <dd class="text-highlighted">
                            <template v-if="delivery === 'now'">As soon as you confirm</template>
                            <template v-else>{{ scheduleLabel }}</template>
                        </dd>
                    </div>
                </dl>
            </UCard>

            <UCard :ui="{ body: 'flex flex-col gap-2.5' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Before you send</h2>
                </template>
                <div v-for="item in checklist" :key="item.label" class="flex items-start gap-2 text-sm">
                    <UIcon
                        :name="item.ok ? 'i-lucide-circle-check' : 'i-lucide-circle-alert'"
                        class="mt-0.5 size-4 shrink-0"
                        :class="item.ok ? 'text-success' : 'text-warning'"
                    />
                    <span :class="item.ok ? 'text-default' : 'text-highlighted'">
                        {{ item.label }}
                        <span class="sr-only">{{ item.ok ? '(done)' : '(not done)' }}</span>
                    </span>
                </div>
                <p v-if="tested && broadcast.last_test_sent_at" class="text-xs text-muted">
                    Last test sent {{ formatDateTime(broadcast.last_test_sent_at) }}.
                </p>
                <p v-else class="text-xs text-muted">Send a test of the current email before scheduling.</p>
                <UButton :label="sendLabel" block class="mt-2" :disabled="!ready" @click="reviewOpen = true" />
            </UCard>
        </aside>
    </div>

    <UModal v-model:open="testOpen" title="Send a test email" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm id="test-form" :state="{ recipients: testRecipients }" :validate="validateTest" @submit="sendTest">
                <div class="flex flex-col gap-4">
                    <UFormField
                        label="Send to"
                        name="recipients"
                        help="Press Enter or comma after each address."
                        :error="testError"
                    >
                        <UInputTags
                            v-model="testRecipients"
                            placeholder="name@example.com"
                            add-on-paste
                            add-on-blur
                            :delimiter="/[,\s]+/"
                            class="w-full"
                            autocomplete="off"
                            spellcheck="false"
                        />
                    </UFormField>
                    <p class="text-xs text-muted">
                        Merge fields are filled from a recent contact. Tests skip tracking and the subject starts with
                        [Test].
                    </p>
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="testOpen = false" />
            <UButton
                type="submit"
                form="test-form"
                label="Send test"
                icon="i-lucide-send"
                :loading="saving || sending"
            />
        </template>
    </UModal>

    <UModal
        v-model:open="reviewOpen"
        :title="delivery === 'now' ? 'Send this broadcast' : 'Schedule this broadcast'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <div class="flex flex-col gap-3 text-sm">
                <p>
                    <span class="font-semibold text-highlighted">{{ form.subject }}</span> goes to
                    <span class="font-semibold text-highlighted">{{ plural(recipients, 'contact') }}</span> in
                    {{ audience?.name }}, under {{ subscriptionType?.name }}.
                </p>
                <p v-if="delivery === 'later'" class="text-muted">
                    Sending starts {{ scheduleLabel }} ({{ timezone }}). You can cancel until then.
                </p>
                <p v-else class="text-muted">Sending starts right away.</p>
                <UAlert
                    v-if="errors.send_at"
                    color="error"
                    variant="subtle"
                    icon="i-lucide-circle-x"
                    :title="errors.send_at"
                />
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="reviewOpen = false" />
            <UButton
                :label="delivery === 'now' ? `Send to ${plural(recipients, 'contact')}` : 'Schedule broadcast'"
                :loading="saving || sending"
                @click="confirmSend"
            />
        </template>
    </UModal>
</template>
