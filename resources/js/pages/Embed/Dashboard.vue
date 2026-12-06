<script setup lang="ts">
import { Head, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import DashboardWidget, { type Metric, type Widget } from '@/components/DashboardWidget.vue';

const props = defineProps<{
    dashboard: { id: number; name: string };
    rangeLabel: string;
    widgets: Widget[];
    metrics: Metric[];
}>();

const page = usePage();

const metricsByKey: Record<string, Metric> = Object.fromEntries(props.metrics.map((metric) => [metric.key, metric]));

// A single-widget embed is the same URL with ?widget=<id>.
const widgetId = computed(() => new URLSearchParams(page.url.split('?')[1]).get('widget'));
const shown = computed(() =>
    widgetId.value === null ? props.widgets : props.widgets.filter((widget) => String(widget.id) === widgetId.value),
);
</script>

<template>
    <Head :title="dashboard.name" />

    <main class="flex min-h-screen flex-col gap-3 bg-default p-3 sm:p-4">
        <header v-if="widgetId === null" class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
            <h1 class="truncate text-base font-semibold text-highlighted">{{ dashboard.name }}</h1>
            <span class="text-xs text-muted">{{ rangeLabel }}</span>
        </header>

        <p
            v-if="!shown.length"
            class="rounded-md border border-dashed border-default px-4 py-6 text-center text-sm text-muted"
        >
            This widget is no longer on the dashboard. Ask the dashboard owner for a new embed code.
        </p>

        <div v-else class="grid grid-cols-1 gap-3" :class="widgetId === null && 'sm:grid-cols-2 lg:grid-cols-4'">
            <div
                v-for="widget in shown"
                :key="widget.id"
                class="min-w-0"
                :class="widgetId === null && widget.size === 'wide' && 'sm:col-span-2'"
            >
                <DashboardWidget :metric="metricsByKey[widget.metric]" :visualization="widget.visualization" compact />
            </div>
        </div>

        <footer class="mt-auto flex justify-end text-[11px] text-muted">
            <AppLogo :size="14" />
        </footer>
    </main>
</template>
