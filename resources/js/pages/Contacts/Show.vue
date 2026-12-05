<script setup lang="ts">
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, lifecycleStages, suppressionReasons } from '@/lib/format';
import type { LifecycleStage, SuppressionReason } from '@/types';

type ActivityType = 'suppression' | 'click' | 'open' | 'sent' | 'note' | 'lifecycle' | 'company' | 'created';

interface Activity {
    id: number;
    type: ActivityType;
    title: string;
    detail: string | null;
    link: { label: string; href: string } | null;
    at: string;
    actor: string | null;
}

const props = defineProps<{
    contact: {
        id: number;
        name: string;
        email: string;
        company: { id: number; name: string; domain: string } | null;
        owner: { id: number; name: string } | null;
        lifecycle_stage: LifecycleStage;
        source: string;
        tags: string[];
        created_at: string;
        custom: Record<string, string | number>;
        engagement: { last_sent_at: string | null; last_opened_at: string | null; last_clicked_at: string | null };
    };
    suppression: { id: number; reason: SuppressionReason; source: string; suppressed_at: string } | null;
    owners: { id: number; name: string }[];
    subscriptions: { id: number; name: string; status: 'subscribed' | 'unsubscribed'; at: string }[];
    memberships: { type: 'list' | 'segment'; id: number; name: string; joined_at: string }[];
    activity: Activity[];
}>();

const toast = useToast();
const confirm = useConfirm();

const stage = ref(props.contact.lifecycle_stage);
const owner = ref(props.contact.owner ? props.contact.owner.id : undefined);
const note = ref('');

watch(stage, (value) => {
    toast.add({
        title: `Lifecycle stage set to ${lifecycleStages[value].label}`,
        icon: 'i-lucide-check',
        color: 'success',
    });
});

watch(owner, (value) => {
    const next = props.owners.find((item) => item.id === value);
    toast.add({ title: `Owner set to ${next ? next.name : 'nobody'}`, icon: 'i-lucide-check', color: 'success' });
});

function saveNote() {
    toast.add({ title: 'Note saved', icon: 'i-lucide-check', color: 'success' });
    note.value = '';
}

async function deleteContact() {
    const confirmed = await confirm({
        title: `Delete ${props.contact.name}?`,
        description:
            'The contact, its notes and its activity are removed. If the address is on the suppression list, it stays there.',
        confirmLabel: 'Delete contact',
    });
    if (!confirmed) {
        return;
    }
    toast.add({ title: `Deleted ${props.contact.name}`, icon: 'i-lucide-trash-2' });
    router.visit('/contacts');
}

const emptyActivity: Record<string, string> = {
    all: 'No activity yet.',
    email: 'No email activity yet.',
    notes: 'No notes yet. Add one above.',
    changes: 'No changes yet.',
};
const filter = ref('all');

const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

const filterTabs = [
    { label: 'All', value: 'all' },
    { label: 'Email', value: 'email' },
    { label: 'Notes', value: 'notes' },
    { label: 'Changes', value: 'changes' },
];

const groups: Record<string, ActivityType[]> = {
    email: ['sent', 'open', 'click', 'suppression'],
    notes: ['note'],
    changes: ['lifecycle', 'company', 'created'],
};

const icons: Record<ActivityType, { icon: string; class: string }> = {
    suppression: { icon: 'i-lucide-shield-ban', class: 'bg-error/10 text-error' },
    click: { icon: 'i-lucide-mouse-pointer-click', class: 'bg-primary/10 text-primary' },
    open: { icon: 'i-lucide-mail-open', class: 'bg-primary/10 text-primary' },
    sent: { icon: 'i-lucide-send', class: 'bg-elevated text-muted' },
    note: { icon: 'i-lucide-sticky-note', class: 'bg-warning/10 text-warning' },
    lifecycle: { icon: 'i-lucide-milestone', class: 'bg-info/10 text-info' },
    company: { icon: 'i-lucide-building-2', class: 'bg-elevated text-muted' },
    created: { icon: 'i-lucide-user-plus', class: 'bg-elevated text-muted' },
};

const visibleActivity = computed(() => {
    if (filter.value === 'all') {
        return props.activity;
    }

    return props.activity.filter((item) => groups[filter.value].includes(item.type));
});

const actions = [
    [
        { label: 'Add to list', icon: 'i-lucide-list-plus' },
        {
            label: 'Export contact',
            icon: 'i-lucide-download',
            onSelect: () => toast.add({ title: 'Export started', icon: 'i-lucide-download' }),
        },
    ],
    [{ label: 'Delete contact', icon: 'i-lucide-trash-2', color: 'error' as const, onSelect: deleteContact }],
];

function engagementDate(value: string | null) {
    return value ? formatDateTime(value) : 'Never';
}
</script>

<template>
    <Head :title="contact.name" />

    <PageHeader :title="contact.name" :back="{ href: '/contacts', label: 'Contacts' }">
        <template #badges>
            <StatusBadge :tone="lifecycleStages[stage].tone">{{ lifecycleStages[stage].label }}</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 flex flex-wrap items-center gap-x-2 text-sm text-muted">
                <span class="font-mono" translate="no">{{ contact.email }}</span>
                <template v-if="contact.company">
                    <span aria-hidden="true">at</span>
                    <Link :href="`/companies/${contact.company.id}`" class="text-highlighted hover:underline">
                        {{ contact.company.name }}
                    </Link>
                </template>
            </p>
        </template>
        <template #actions>
            <UDropdownMenu :items="actions" :content="{ align: 'end' }">
                <UButton icon="i-lucide-ellipsis" color="neutral" variant="outline" aria-label="More actions" />
            </UDropdownMenu>
        </template>
    </PageHeader>

    <UAlert
        v-if="suppression"
        color="error"
        variant="soft"
        icon="i-lucide-shield-ban"
        :title="`${suppressionReasons[suppression.reason].label} from ${suppression.source} on ${formatDate(suppression.suppressed_at)}`"
        description="No campaign or sequence email is sent to this address until someone removes it from the suppression list."
        :actions="[
            { label: 'View suppression', color: 'error', variant: 'outline', to: `/suppressions/${suppression.id}` },
        ]"
    />

    <div class="grid gap-6 lg:grid-cols-[340px_1fr]">
        <aside class="flex flex-col gap-4">
            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Properties</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="stage-label" class="text-muted">Lifecycle stage</dt>
                        <dd>
                            <USelect
                                v-model="stage"
                                :items="stageOptions"
                                value-key="value"
                                size="sm"
                                variant="ghost"
                                aria-labelledby="stage-label"
                                class="w-36"
                            />
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 px-4 py-2">
                        <dt id="owner-label" class="text-muted">Owner</dt>
                        <dd>
                            <USelect
                                v-model="owner"
                                :items="owners"
                                value-key="id"
                                label-key="name"
                                size="sm"
                                variant="ghost"
                                aria-labelledby="owner-label"
                                class="w-36"
                            />
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Company</dt>
                        <dd>
                            <Link
                                v-if="contact.company"
                                :href="`/companies/${contact.company.id}`"
                                class="text-highlighted hover:underline"
                            >
                                {{ contact.company.name }}
                            </Link>
                            <span v-else class="text-muted">None</span>
                        </dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Source</dt>
                        <dd>{{ contact.source }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Created</dt>
                        <dd>{{ formatDate(contact.created_at) }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Tags</dt>
                        <dd class="flex flex-wrap justify-end gap-1">
                            <UBadge
                                v-for="tag in contact.tags"
                                :key="tag"
                                :label="tag"
                                color="neutral"
                                variant="outline"
                                size="sm"
                            />
                        </dd>
                    </div>
                    <div
                        v-for="(value, key) in contact.custom"
                        :key="key"
                        class="flex justify-between gap-4 px-4 py-2.5"
                    >
                        <dt class="text-muted">{{ key }}</dt>
                        <dd>{{ value }}</dd>
                    </div>
                </dl>
                <template #footer>
                    <UButton label="Edit properties" icon="i-lucide-pencil" color="neutral" variant="ghost" size="sm" />
                </template>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Email engagement</h2></template>
                <dl class="divide-y divide-default text-sm">
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last sent</dt>
                        <dd class="tabular-nums">{{ engagementDate(contact.engagement.last_sent_at) }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last opened</dt>
                        <dd class="tabular-nums">{{ engagementDate(contact.engagement.last_opened_at) }}</dd>
                    </div>
                    <div class="flex justify-between gap-4 px-4 py-2.5">
                        <dt class="text-muted">Last clicked</dt>
                        <dd class="tabular-nums">{{ engagementDate(contact.engagement.last_clicked_at) }}</dd>
                    </div>
                </dl>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Subscriptions</h2></template>
                <p v-if="!subscriptions.length" class="px-4 py-3 text-sm text-muted">No subscription types yet.</p>
                <ul v-else class="divide-y divide-default text-sm">
                    <li
                        v-for="subscription in subscriptions"
                        :key="subscription.id"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <div>
                            <div>{{ subscription.name }}</div>
                            <div class="text-xs text-muted">Since {{ formatDate(subscription.at) }}</div>
                        </div>
                        <StatusBadge :tone="subscription.status === 'subscribed' ? 'ok' : 'neutral'">
                            {{ subscription.status === 'subscribed' ? 'Subscribed' : 'Opted out' }}
                        </StatusBadge>
                    </li>
                </ul>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header><h2 class="text-sm font-semibold text-highlighted">Lists and segments</h2></template>
                <p v-if="!memberships.length" class="px-4 py-3 text-sm text-muted">Not in any list or segment.</p>
                <ul v-else class="divide-y divide-default text-sm">
                    <li
                        v-for="membership in memberships"
                        :key="`${membership.type}-${membership.id}`"
                        class="flex items-center justify-between gap-4 px-4 py-2.5"
                    >
                        <Link
                            :href="
                                membership.type === 'list'
                                    ? `/lists/${membership.id}`
                                    : `/segments/${membership.id}/edit`
                            "
                            class="flex items-center gap-2 hover:underline"
                        >
                            <UIcon
                                :name="membership.type === 'list' ? 'i-lucide-list' : 'i-lucide-list-filter'"
                                class="size-4 text-muted"
                            />
                            {{ membership.name }}
                        </Link>
                        <span class="text-xs text-muted">Joined {{ formatDate(membership.joined_at) }}</span>
                    </li>
                </ul>
            </UCard>
        </aside>

        <section class="flex min-w-0 flex-col gap-4">
            <UCard>
                <div class="flex flex-col gap-3">
                    <UTextarea
                        v-model="note"
                        :rows="3"
                        placeholder="Add a note about this contact…"
                        aria-label="Note"
                        class="w-full"
                        autoresize
                    />
                    <div class="flex justify-end">
                        <UButton label="Save note" :disabled="!note.trim()" @click="saveNote" />
                    </div>
                </div>
            </UCard>

            <div class="flex items-center justify-between">
                <h2 class="text-sm font-semibold text-highlighted">Activity</h2>
                <UTabs v-model="filter" :items="filterTabs" :content="false" size="xs" variant="pill" />
            </div>

            <p
                v-if="!visibleActivity.length"
                class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
            >
                {{ emptyActivity[filter] }}
            </p>
            <ol v-else class="relative flex flex-col">
                <li v-for="(item, index) in visibleActivity" :key="item.id" class="relative flex gap-3 pb-5">
                    <span
                        v-if="index < visibleActivity.length - 1"
                        class="absolute top-8 bottom-0 left-4 w-px bg-(--ui-border-accented)"
                        aria-hidden="true"
                    />
                    <span
                        class="relative grid size-8 shrink-0 place-items-center rounded-full"
                        :class="icons[item.type].class"
                    >
                        <UIcon :name="icons[item.type].icon" class="size-4" />
                    </span>
                    <div class="min-w-0 flex-1 pt-1">
                        <div class="flex flex-wrap items-baseline justify-between gap-x-4">
                            <p class="text-sm font-medium text-highlighted">{{ item.title }}</p>
                            <time :datetime="item.at" class="text-xs text-muted tabular-nums">
                                {{ formatDateTime(item.at) }}
                            </time>
                        </div>
                        <p
                            v-if="item.detail"
                            class="mt-1 text-sm break-words text-muted"
                            :class="
                                item.type === 'note' && 'rounded-md border border-default bg-default p-3 text-default'
                            "
                        >
                            {{ item.detail }}
                        </p>
                        <div class="mt-1 flex flex-wrap gap-x-3 text-xs text-muted">
                            <span v-if="item.actor">By {{ item.actor }}</span>
                            <Link v-if="item.link" :href="item.link.href" class="text-primary hover:underline">
                                {{ item.link.label }}
                            </Link>
                        </div>
                    </div>
                </li>
            </ol>
        </section>
    </div>
</template>
