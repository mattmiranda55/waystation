<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import CampaignStatusBadge, { type CampaignStatus } from '@/components/CampaignStatusBadge.vue';
import PageHeader from '@/components/PageHeader.vue';
import { formatDateTime, formatNumber } from '@/lib/format';

interface Audience {
    key: string;
    type: 'list' | 'segment';
    id: number;
    name: string;
    contacts: number;
    suppressed: number;
    opted_out: number;
}

interface Template {
    id: number;
    name: string;
    has_unsubscribe_link: boolean;
    html: string;
}

const props = defineProps<{
    campaign: {
        id: number;
        name: string;
        status: CampaignStatus;
        from_name: string;
        from_local: string;
        from_domain: string;
        reply_to: string;
        subject: string;
        preheader: string;
        audience_key: string;
        subscription_type_id: number;
        template_id: number;
        track_opens: boolean;
        track_clicks: boolean;
        scheduled_at: string | null;
        last_test_sent_at: string | null;
        updated_at: string;
        updated_by: { id: number; name: string };
    };
    timezone: string;
    sendingDomains: { domain: string; verified: boolean }[];
    audiences: Audience[];
    subscriptionTypes: { id: number; name: string; description: string }[];
    templates: Template[];
}>();

const form = ref({ ...props.campaign });
const delivery = ref<'now' | 'later'>('later');
const sendDate = ref('2026-12-10');
const sendTime = ref('10:00');
const testOpen = ref(false);
const testRecipients = ref('matt@example.com, priya@northwind.io');
const reviewOpen = ref(false);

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
    props.subscriptionTypes.map((type) => ({ label: type.name, value: type.id, description: type.description })),
);

const templateItems = computed(() => props.templates.map((template) => ({ label: template.name, value: template.id })));

const audience = computed(() => props.audiences.find((item) => item.key === form.value.audience_key));
const subscriptionType = computed(() =>
    props.subscriptionTypes.find((type) => type.id === form.value.subscription_type_id),
);
const template = computed(() => props.templates.find((item) => item.id === form.value.template_id));
const fromDomain = computed(() => props.sendingDomains.find((domain) => domain.domain === form.value.from_domain));
const recipients = computed(() => {
    if (!audience.value) {
        return 0;
    }

    return audience.value.contacts - audience.value.suppressed - audience.value.opted_out;
});

const checklist = computed(() => [
    { label: 'Sending domain verified', ok: fromDomain.value?.verified === true },
    { label: 'Subject and preheader set', ok: form.value.subject.trim() !== '' && form.value.preheader.trim() !== '' },
    { label: 'Audience has recipients', ok: recipients.value > 0 },
    { label: 'Subscription type chosen', ok: subscriptionType.value !== undefined },
    { label: 'Template has an unsubscribe link', ok: template.value?.has_unsubscribe_link === true },
    { label: 'Test email sent', ok: form.value.last_test_sent_at !== null },
]);
const ready = computed(() => checklist.value.every((item) => item.ok));

const deliveryItems = [
    { value: 'now', label: 'Send now', description: 'Starts as soon as you confirm, throttled to the SES send rate.' },
    { value: 'later', label: 'Schedule for later', description: 'Pick a date and time in the install timezone.' },
];

const sendLabel = computed(() => (delivery.value === 'now' ? 'Send campaign' : 'Schedule campaign'));
</script>

<template>
    <Head :title="`Edit ${campaign.name}`" />

    <PageHeader :title="form.name" :back="{ href: '/campaigns', label: 'Campaigns' }">
        <template #badges>
            <CampaignStatusBadge :status="campaign.status" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Last saved {{ formatDateTime(campaign.updated_at) }} by {{ campaign.updated_by.name }}.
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
            <UButton label="Save draft" color="neutral" variant="outline" />
            <UButton :label="`Review and ${delivery === 'now' ? 'send' : 'schedule'}`" @click="reviewOpen = true" />
        </template>
    </PageHeader>

    <div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <div class="flex flex-col gap-6">
            <UCard title="Details" :ui="{ body: 'grid gap-4 sm:grid-cols-2' }">
                <UFormField label="Campaign name" help="Only your team sees this." class="sm:col-span-2">
                    <UInput v-model="form.name" class="w-full" />
                </UFormField>
                <UFormField label="From name">
                    <UInput v-model="form.from_name" class="w-full" />
                </UFormField>
                <UFormField label="From address">
                    <UFieldGroup class="w-full">
                        <UInput v-model="form.from_local" class="w-28" />
                        <USelect
                            v-model="form.from_domain"
                            :items="domainItems"
                            class="flex-1"
                            icon="i-lucide-at-sign"
                        />
                    </UFieldGroup>
                </UFormField>
                <UFormField label="Reply-to" class="sm:col-span-2">
                    <UInput v-model="form.reply_to" type="email" class="w-full" />
                </UFormField>
                <UFormField label="Subject" class="sm:col-span-2" :hint="`${form.subject.length} characters`">
                    <UInput v-model="form.subject" class="w-full" />
                </UFormField>
                <UFormField
                    label="Preheader"
                    help="Shown after the subject in most inboxes."
                    class="sm:col-span-2"
                    :hint="`${form.preheader.length} characters`"
                >
                    <UInput v-model="form.preheader" class="w-full" />
                </UFormField>
            </UCard>

            <UCard title="Audience">
                <div class="grid gap-4 sm:grid-cols-2">
                    <UFormField label="Send to">
                        <USelectMenu
                            v-model="form.audience_key"
                            :items="audienceItems"
                            value-key="value"
                            class="w-full"
                            :search-input="{ placeholder: 'Search lists and segments' }"
                        />
                    </UFormField>
                    <UFormField label="Subscription type" help="Contacts who opted out of this type are skipped.">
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
                    class="mt-5 grid grid-cols-2 gap-px overflow-hidden rounded-md border border-default bg-(--ui-border) sm:grid-cols-4"
                >
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">In {{ audience.type === 'list' ? 'list' : 'segment' }}</dt>
                        <dd class="mt-1 text-lg font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(audience.contacts) }}
                        </dd>
                    </div>
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">Suppressed</dt>
                        <dd class="mt-1 text-lg font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(audience.suppressed) }}
                        </dd>
                    </div>
                    <div class="bg-default px-4 py-3">
                        <dt class="text-xs text-muted">Opted out of {{ subscriptionType?.name }}</dt>
                        <dd class="mt-1 text-lg font-semibold text-highlighted tabular-nums">
                            {{ formatNumber(audience.opted_out) }}
                        </dd>
                    </div>
                    <div class="bg-primary/10 px-4 py-3">
                        <dt class="text-xs text-primary">Will receive</dt>
                        <dd class="mt-1 text-lg font-semibold text-primary tabular-nums">
                            {{ formatNumber(recipients) }}
                        </dd>
                    </div>
                </dl>
                <p v-if="audience?.type === 'segment'" class="mt-3 text-xs text-muted">
                    Segment membership is recalculated right before the send starts, so this number can change.
                </p>
            </UCard>

            <UCard title="Content">
                <div class="flex flex-wrap items-end gap-3">
                    <UFormField label="Template" class="min-w-64 flex-1">
                        <USelect v-model="form.template_id" :items="templateItems" value-key="value" class="w-full" />
                    </UFormField>
                    <UButton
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
                    description="Add {{unsubscribe_url}} to the template. Gmail and Yahoo require it for bulk mail."
                />
                <div class="mt-4 overflow-hidden rounded-md border border-default bg-elevated/60 p-3">
                    <iframe
                        v-if="template"
                        :srcdoc="template.html"
                        title="Template preview"
                        sandbox=""
                        class="h-[440px] w-full rounded bg-white"
                    />
                </div>
            </UCard>

            <UCard title="Tracking" :ui="{ body: 'flex flex-col gap-4' }">
                <USwitch
                    v-model="form.track_opens"
                    label="Track opens"
                    description="Adds a tracking pixel. Likely machine opens, such as Apple Mail Privacy Protection, are flagged in the report."
                />
                <USwitch
                    v-model="form.track_clicks"
                    label="Track clicks"
                    description="Rewrites links to pass through Waystation before reaching their destination."
                />
            </UCard>

            <UCard title="Delivery">
                <URadioGroup
                    v-model="delivery"
                    :items="deliveryItems"
                    value-key="value"
                    variant="card"
                    orientation="horizontal"
                />
                <div v-if="delivery === 'later'" class="mt-4 flex flex-wrap items-end gap-3">
                    <UFormField label="Date">
                        <UInput v-model="sendDate" type="date" />
                    </UFormField>
                    <UFormField label="Time">
                        <UInput v-model="sendTime" type="time" />
                    </UFormField>
                    <p class="pb-2 text-sm text-muted">
                        <UIcon name="i-lucide-globe" class="mr-1 inline size-3.5 align-[-2px]" />
                        {{ timezone }}, the install timezone
                    </p>
                </div>
            </UCard>
        </div>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-4">
            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <div>
                    <div class="text-xs text-muted">Will receive</div>
                    <div class="text-3xl font-semibold text-highlighted tabular-nums">
                        {{ formatNumber(recipients) }}
                    </div>
                    <div class="text-xs text-muted">contacts in {{ audience?.name }}</div>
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
                        <dd class="text-highlighted">{{ subscriptionType?.name }}</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-muted">Delivery</dt>
                        <dd class="text-highlighted">
                            <template v-if="delivery === 'now'">As soon as you confirm</template>
                            <template v-else>{{ sendDate }} at {{ sendTime }}, {{ timezone }}</template>
                        </dd>
                    </div>
                </dl>
            </UCard>

            <UCard title="Before you send" :ui="{ body: 'flex flex-col gap-2.5' }">
                <div v-for="item in checklist" :key="item.label" class="flex items-start gap-2 text-sm">
                    <UIcon
                        :name="item.ok ? 'i-lucide-circle-check' : 'i-lucide-circle-alert'"
                        class="mt-0.5 size-4 shrink-0"
                        :class="item.ok ? 'text-success' : 'text-warning'"
                    />
                    <span :class="item.ok ? 'text-default' : 'text-highlighted'">{{ item.label }}</span>
                </div>
                <p v-if="campaign.last_test_sent_at" class="text-xs text-muted">
                    Last test sent {{ formatDateTime(campaign.last_test_sent_at) }}.
                </p>
                <UButton :label="sendLabel" block class="mt-2" :disabled="!ready" @click="reviewOpen = true" />
            </UCard>
        </aside>
    </div>

    <UModal v-model:open="testOpen" title="Send a test email">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Send to" help="Separate addresses with commas.">
                    <UInput v-model="testRecipients" class="w-full" />
                </UFormField>
                <p class="text-xs text-muted">
                    Merge fields are filled from the first contact in the audience. Tests skip tracking and the subject
                    starts with [Test].
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="testOpen = false" />
                <UButton label="Send test" icon="i-lucide-send" @click="testOpen = false" />
            </div>
        </template>
    </UModal>

    <UModal v-model:open="reviewOpen" :title="delivery === 'now' ? 'Send this campaign' : 'Schedule this campaign'">
        <template #body>
            <div class="flex flex-col gap-3 text-sm">
                <p>
                    <span class="font-semibold text-highlighted">{{ form.subject }}</span> goes to
                    <span class="font-semibold text-highlighted">{{ formatNumber(recipients) }}</span> contacts in
                    {{ audience?.name }}, under {{ subscriptionType?.name }}.
                </p>
                <p v-if="delivery === 'later'" class="text-muted">
                    Sending starts {{ sendDate }} at {{ sendTime }} ({{ timezone }}). You can cancel until then.
                </p>
                <p v-else class="text-muted">Sending starts right away. You can pause it while it is sending.</p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="reviewOpen = false" />
                <UButton
                    :label="delivery === 'now' ? `Send to ${formatNumber(recipients)} contacts` : 'Schedule campaign'"
                    @click="reviewOpen = false"
                />
            </div>
        </template>
    </UModal>
</template>
