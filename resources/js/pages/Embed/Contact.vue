<script setup lang="ts">
import { Head, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import BrandLogo from '@/components/BrandLogo.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatDateTime, lifecycleStages, suppressionReasons } from '@/lib/format';
import type { LifecycleStage, SuppressionReason } from '@/types';

type ActivityType = 'created' | 'note' | 'lifecycle' | 'sent' | 'open' | 'click' | 'received' | 'bounce';

const props = defineProps<{
    appUrl: string;
    contact: {
        id: number;
        name: string;
        email: string;
        job_title: string | null;
        company: { id: number; name: string; domain: string | null } | null;
        owner: { id: number; name: string } | null;
        lifecycle_stage: LifecycleStage;
        tags: string[];
        properties: Record<string, string>;
    };
    suppression: { reason: SuppressionReason; source: string; suppressed_at: string } | null;
    activity: {
        id: string;
        type: ActivityType;
        title: string;
        detail: string | null;
        link: { label: string; href: string } | null;
        at: string;
        actor: string | null;
    }[];
}>();

const page = usePage();
const toast = useToast();

const readOnly = computed(() => page.props.embed?.read_only === true);

const icons: Record<ActivityType, { icon: string; class: string }> = {
    click: { icon: 'i-lucide-mouse-pointer-click', class: 'bg-primary/10 text-primary' },
    open: { icon: 'i-lucide-mail-open', class: 'bg-primary/10 text-primary' },
    sent: { icon: 'i-lucide-send', class: 'bg-elevated text-muted' },
    received: { icon: 'i-lucide-mail', class: 'bg-info/10 text-info' },
    bounce: { icon: 'i-lucide-mail-x', class: 'bg-error/10 text-error' },
    note: { icon: 'i-lucide-sticky-note', class: 'bg-warning/10 text-warning' },
    lifecycle: { icon: 'i-lucide-milestone', class: 'bg-info/10 text-info' },
    created: { icon: 'i-lucide-user-plus', class: 'bg-elevated text-muted' },
};

const appLink = (href: string) => new URL(href, props.appUrl).toString();

const noteOpen = ref(false);
const note = ref('');
const savingNote = ref(false);

function saveNote() {
    router.post(
        `/embed/contacts/${props.contact.id}/notes`,
        { body: note.value },
        {
            preserveScroll: true,
            onStart: () => (savingNote.value = true),
            onFinish: () => (savingNote.value = false),
            onSuccess: () => {
                toast.add({ title: 'Note saved', icon: 'i-lucide-check', color: 'success' });
                note.value = '';
                noteOpen.value = false;
            },
        },
    );
}
</script>

<template>
    <Head :title="contact.name" />

    <div class="min-h-screen bg-default p-4 text-sm sm:p-5">
        <header class="flex flex-wrap items-start gap-3">
            <UAvatar :alt="contact.name" size="lg" class="bg-primary/10 text-primary" />
            <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                    <h1 class="text-base font-semibold text-highlighted">{{ contact.name }}</h1>
                    <StatusBadge :tone="lifecycleStages[contact.lifecycle_stage].tone">
                        {{ lifecycleStages[contact.lifecycle_stage].label }}
                    </StatusBadge>
                </div>
                <p v-if="contact.job_title || contact.company" class="text-muted">
                    {{ contact.job_title && contact.company ? `${contact.job_title} at ` : contact.job_title }}
                    <span v-if="contact.company" class="text-highlighted">{{ contact.company.name }}</span>
                </p>
                <p class="truncate font-mono text-xs text-muted" translate="no">{{ contact.email }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
                <UBadge v-if="readOnly" icon="i-lucide-lock" label="Read-only" color="neutral" variant="subtle" />
                <UButton
                    label="Open in Waystation"
                    trailing-icon="i-lucide-external-link"
                    color="neutral"
                    variant="outline"
                    size="xs"
                    :to="appUrl"
                    target="_blank"
                />
            </div>
        </header>

        <UAlert
            v-if="suppression"
            color="error"
            variant="soft"
            icon="i-lucide-shield-ban"
            class="mt-4"
            :title="`${suppressionReasons[suppression.reason].label} from ${suppression.source} on ${formatDate(suppression.suppressed_at)}`"
            description="No broadcast, drip or sequence email goes to this address."
        />

        <dl class="mt-4 grid grid-cols-1 gap-x-6 gap-y-2.5 rounded-md border border-default p-3 sm:grid-cols-2">
            <div class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">Owner</dt>
                <dd v-if="contact.owner" class="sm:mt-0.5">{{ contact.owner.name }}</dd>
                <dd v-else class="text-muted sm:mt-0.5">Unassigned</dd>
            </div>
            <div class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">Company</dt>
                <dd v-if="contact.company" class="sm:mt-0.5">
                    {{ contact.company.name }}
                    <span class="font-mono text-xs text-muted" translate="no">{{ contact.company.domain }}</span>
                </dd>
                <dd v-else class="text-muted sm:mt-0.5">None</dd>
            </div>
            <div v-for="(value, key) in contact.properties" :key="key" class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">{{ key }}</dt>
                <dd class="sm:mt-0.5">{{ value }}</dd>
            </div>
            <div v-if="contact.tags.length" class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">Tags</dt>
                <dd class="flex flex-wrap justify-end gap-1 sm:mt-1 sm:justify-start">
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
        </dl>

        <section class="mt-5">
            <div class="mb-3 flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Recent activity</h2>
                <UButton
                    v-if="!readOnly && !noteOpen"
                    label="Add note"
                    icon="i-lucide-sticky-note"
                    color="neutral"
                    variant="outline"
                    size="xs"
                    @click="noteOpen = true"
                />
            </div>

            <div v-if="noteOpen" class="mb-4 flex flex-col gap-2">
                <UTextarea
                    v-model="note"
                    :rows="3"
                    placeholder="Add a note about this contact…"
                    aria-label="Note"
                    class="w-full"
                    autoresize
                />
                <div class="flex justify-end gap-2">
                    <UButton label="Cancel" color="neutral" variant="ghost" size="sm" @click="noteOpen = false" />
                    <UButton
                        label="Save note"
                        size="sm"
                        :disabled="!note.trim()"
                        :loading="savingNote"
                        @click="saveNote"
                    />
                </div>
            </div>

            <p
                v-if="!activity.length"
                class="rounded-md border border-dashed border-default px-4 py-6 text-center text-muted"
            >
                No activity yet.
            </p>
            <ol v-else class="flex flex-col">
                <li v-for="(item, index) in activity" :key="item.id" class="relative flex gap-3 pb-4">
                    <span
                        v-if="index < activity.length - 1"
                        class="absolute top-7 bottom-0 left-3.5 w-px bg-(--ui-border-accented)"
                        aria-hidden="true"
                    />
                    <span
                        class="relative grid size-7 shrink-0 place-items-center rounded-full"
                        :class="icons[item.type].class"
                    >
                        <UIcon :name="icons[item.type].icon" class="size-3.5" />
                    </span>
                    <div class="min-w-0 flex-1 pt-0.5">
                        <div class="flex flex-wrap items-baseline justify-between gap-x-3">
                            <p class="font-medium text-highlighted">{{ item.title }}</p>
                            <time :datetime="item.at" class="text-xs text-muted tabular-nums">
                                {{ formatDateTime(item.at) }}
                            </time>
                        </div>
                        <p
                            v-if="item.detail"
                            class="mt-1 break-words text-muted"
                            :class="item.type === 'note' && 'rounded-md border border-default p-2.5 text-default'"
                        >
                            {{ item.detail }}
                        </p>
                        <a
                            v-if="item.link"
                            :href="appLink(item.link.href)"
                            target="_blank"
                            class="mt-1 inline-block text-xs text-primary hover:underline"
                        >
                            {{ item.link.label }}
                        </a>
                        <p v-if="item.actor" class="mt-1 text-xs text-muted">By {{ item.actor }}</p>
                    </div>
                </li>
            </ol>
        </section>

        <footer class="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-default pt-3 text-xs">
            <BrandLogo :size="16" />
            <a :href="appUrl" target="_blank" class="text-primary hover:underline">View all activity in Waystation</a>
        </footer>
    </div>
</template>
