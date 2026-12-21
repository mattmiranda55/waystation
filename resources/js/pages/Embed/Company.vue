<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import BrandLogo from '@/components/BrandLogo.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatNumber, lifecycleStages } from '@/lib/format';
import type { LifecycleStage } from '@/types';

interface CompanyContact {
    id: number;
    name: string;
    email: string;
    job_title: string | null;
    lifecycle_stage: LifecycleStage;
    owner: { id: number; name: string } | null;
    reports_to: number | null;
}

type Guide = 'line' | 'none' | 'branch' | 'last';

const props = defineProps<{
    appUrl: string;
    company: {
        id: number;
        name: string;
        domain: string | null;
        owner: { id: number; name: string } | null;
        contacts_count: number;
        properties: Record<string, string>;
    };
    contacts: CompanyContact[];
}>();

const page = usePage();
const readOnly = computed(() => page.props.embed?.read_only === true);

function reportsOf(id: number) {
    return props.contacts.filter((contact) => contact.reports_to === id);
}

function rowsUnder(id: number, prefix: Guide[]): { contact: CompanyContact; guides: Guide[] }[] {
    const reports = reportsOf(id);

    return reports.flatMap((contact, index) => {
        const last = index === reports.length - 1;

        return [
            { contact, guides: [...prefix, last ? 'last' : 'branch'] },
            ...rowsUnder(contact.id, [...prefix, last ? 'none' : 'line']),
        ];
    });
}

const topLevel = props.contacts.filter((contact) => contact.reports_to === null);
const chartRows = topLevel
    .filter((contact) => reportsOf(contact.id).length)
    .flatMap((contact) => [{ contact, guides: [] as Guide[] }, ...rowsUnder(contact.id, [])]);
const unlinked = topLevel.filter((contact) => !reportsOf(contact.id).length);

const tab = ref('chart');
const tabs = [
    { label: 'Org chart', value: 'chart' },
    { label: 'Contacts', value: 'contacts' },
];
</script>

<template>
    <Head :title="company.name" />

    <div class="min-h-screen bg-default p-4 text-sm sm:p-5">
        <header class="flex flex-wrap items-start gap-3">
            <span class="grid size-10 shrink-0 place-items-center rounded-md bg-primary/10 text-primary">
                <UIcon name="i-lucide-building-2" class="size-5" />
            </span>
            <div class="min-w-0 flex-1">
                <h1 class="text-base font-semibold text-highlighted">{{ company.name }}</h1>
                <p class="truncate font-mono text-xs text-muted" translate="no">{{ company.domain }}</p>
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

        <dl class="mt-4 grid grid-cols-1 gap-x-6 gap-y-2.5 rounded-md border border-default p-3 sm:grid-cols-3">
            <div class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">Owner</dt>
                <dd v-if="company.owner" class="sm:mt-0.5">{{ company.owner.name }}</dd>
                <dd v-else class="text-muted sm:mt-0.5">Unassigned</dd>
            </div>
            <div class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">Contacts</dt>
                <dd class="tabular-nums sm:mt-0.5">{{ formatNumber(company.contacts_count) }}</dd>
            </div>
            <div v-for="(value, key) in company.properties" :key="key" class="flex justify-between gap-4 sm:block">
                <dt class="text-xs text-muted">{{ key }}</dt>
                <dd class="sm:mt-0.5">{{ value }}</dd>
            </div>
        </dl>

        <section class="mt-5">
            <UTabs v-model="tab" :items="tabs" :content="false" size="xs" variant="pill" class="mb-3 w-fit" />

            <p
                v-if="!contacts.length"
                class="rounded-md border border-dashed border-default px-4 py-6 text-center text-muted"
            >
                No contacts at {{ company.name }} yet.
            </p>

            <template v-else-if="tab === 'chart'">
                <p
                    v-if="!chartRows.length"
                    class="rounded-md border border-dashed border-default px-4 py-6 text-center text-muted"
                >
                    No reporting lines yet. Set "Reports to" on contacts in Waystation to build the chart.
                </p>
                <ul v-else aria-label="Org chart">
                    <li v-for="row in chartRows" :key="row.contact.id" class="flex items-stretch">
                        <span
                            v-for="(guide, index) in row.guides"
                            :key="index"
                            class="relative w-5 shrink-0"
                            aria-hidden="true"
                        >
                            <span
                                v-if="guide === 'line' || guide === 'branch'"
                                class="absolute inset-y-0 left-2.5 w-px bg-(--ui-border-accented)"
                            />
                            <span
                                v-if="guide === 'last'"
                                class="absolute top-0 left-2.5 h-1/2 w-px bg-(--ui-border-accented)"
                            />
                            <span
                                v-if="guide === 'branch' || guide === 'last'"
                                class="absolute top-1/2 right-0 left-2.5 h-px bg-(--ui-border-accented)"
                            />
                        </span>
                        <div
                            class="my-1 flex min-w-0 flex-1 items-center gap-2.5 rounded-md border border-default px-2.5 py-1.5"
                        >
                            <UAvatar :alt="row.contact.name" size="xs" />
                            <div class="min-w-0 flex-1">
                                <Link
                                    :href="`/embed/contacts/${row.contact.id}`"
                                    class="block truncate font-medium text-highlighted hover:underline"
                                >
                                    {{ row.contact.name }}
                                </Link>
                                <div class="truncate text-xs text-muted">
                                    {{ row.contact.job_title ? row.contact.job_title : 'No job title' }}
                                </div>
                            </div>
                            <StatusBadge
                                :tone="lifecycleStages[row.contact.lifecycle_stage].tone"
                                class="hidden sm:inline-flex"
                            >
                                {{ lifecycleStages[row.contact.lifecycle_stage].label }}
                            </StatusBadge>
                        </div>
                    </li>
                </ul>

                <div v-if="unlinked.length" class="mt-4">
                    <h2 class="mb-2 text-xs font-medium text-muted">No reporting line</h2>
                    <ul class="flex flex-wrap gap-2">
                        <li v-for="contact in unlinked" :key="contact.id">
                            <Link
                                :href="`/embed/contacts/${contact.id}`"
                                class="flex items-center gap-2 rounded-md border border-default px-2.5 py-1.5 hover:bg-elevated/50"
                            >
                                <UAvatar :alt="contact.name" size="2xs" />
                                <span class="font-medium text-highlighted">{{ contact.name }}</span>
                                <span v-if="contact.job_title" class="text-xs text-muted">{{ contact.job_title }}</span>
                            </Link>
                        </li>
                    </ul>
                </div>
            </template>

            <ul v-else class="divide-y divide-default rounded-md border border-default">
                <li
                    v-for="contact in contacts"
                    :key="contact.id"
                    class="flex flex-col gap-1.5 px-3 py-2.5 sm:flex-row sm:items-center sm:gap-4"
                >
                    <div class="min-w-0 flex-1">
                        <Link
                            :href="`/embed/contacts/${contact.id}`"
                            class="font-medium text-highlighted hover:underline"
                        >
                            {{ contact.name }}
                        </Link>
                        <span v-if="contact.job_title" class="text-muted">, {{ contact.job_title }}</span>
                        <div class="truncate font-mono text-xs text-muted" translate="no">{{ contact.email }}</div>
                    </div>
                    <div class="flex items-center gap-3">
                        <StatusBadge :tone="lifecycleStages[contact.lifecycle_stage].tone">
                            {{ lifecycleStages[contact.lifecycle_stage].label }}
                        </StatusBadge>
                        <span class="w-24 truncate text-xs text-muted">
                            {{ contact.owner ? contact.owner.name : 'Unassigned' }}
                        </span>
                    </div>
                </li>
            </ul>
        </section>

        <footer class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-default pt-3 text-xs">
            <BrandLogo :size="16" />
            <a :href="appUrl" target="_blank" class="text-primary hover:underline">
                View all {{ formatNumber(company.contacts_count) }} contacts in Waystation
            </a>
        </footer>
    </div>
</template>
