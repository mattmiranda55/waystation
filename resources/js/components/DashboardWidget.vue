<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui';
import { computed, useId } from 'vue';

import { formatNumber, formatPercent, plural, ratio } from '@/lib/format';

export type Visualization = 'stat' | 'line' | 'area' | 'bar' | 'table';
export type WidgetSize = 'small' | 'wide';
export type CellFormat = 'text' | 'number' | 'percent' | 'days';
export type Cell = string | number | null;

export interface MetricStat {
    value: number;
    previous: number;
    format: 'number' | 'percent';
}

export interface Metric {
    key: string;
    label: string;
    area: string;
    summary: string;
    stat: MetricStat | null;
    chart: {
        index: string;
        categories: { key: string; label: string }[];
        rows: Record<string, Cell>[];
        stacked: boolean;
    } | null;
    table: { columns: { key: string; label: string; format: CellFormat }[]; rows: Record<string, Cell>[] } | null;
}

export interface Widget {
    id: number;
    metric: string;
    visualization: Visualization;
    size: WidgetSize;
}

const props = defineProps<{ metric: Metric; visualization: Visualization; compact?: boolean }>();

const headingId = useId();

const chartType = computed(() =>
    props.visualization === 'line' || props.visualization === 'area' || props.visualization === 'bar'
        ? props.visualization
        : null,
);

function formatCell(value: Cell, format: CellFormat) {
    if (value === null) {
        return 'None';
    }
    if (typeof value === 'string') {
        return value;
    }
    if (format === 'percent') {
        return formatPercent(value);
    }
    if (format === 'days') {
        return plural(value, 'day');
    }

    return formatNumber(value);
}

function statValue(stat: MetricStat) {
    return stat.format === 'percent' ? formatPercent(stat.value) : formatNumber(stat.value);
}

function statChange(stat: MetricStat) {
    const diff = stat.value - stat.previous;
    if (diff === 0) {
        return { icon: 'i-lucide-minus', text: 'No change on previous period' };
    }

    const icon = diff > 0 ? 'i-lucide-trending-up' : 'i-lucide-trending-down';
    const direction = diff > 0 ? 'Up' : 'Down';
    if (stat.format === 'percent') {
        return { icon, text: `${direction} ${Math.abs(diff * 100).toFixed(1)} points on previous period` };
    }

    const change = ratio(Math.abs(diff), stat.previous);
    if (change === null) {
        return { icon, text: 'No data for the previous period' };
    }

    return { icon, text: `${direction} ${formatPercent(change)} on previous period` };
}

const right = { class: { th: 'text-right', td: 'text-right tabular-nums' } };

const columns = computed<TableColumn<Record<string, Cell>>[]>(() => {
    if (!props.metric.table) {
        return [];
    }

    return props.metric.table.columns.map((column) => ({
        accessorKey: column.key,
        header: column.label,
        cell: ({ row }) => formatCell(row.original[column.key], column.format),
        meta: column.format === 'text' ? undefined : right,
    }));
});

const chartHeight = computed(() => (props.compact ? 160 : 208));
</script>

<template>
    <section
        class="flex h-full min-w-0 flex-col overflow-hidden rounded-md border border-default bg-default"
        :aria-labelledby="headingId"
    >
        <header class="flex min-h-11 items-center justify-between gap-2 px-4 pt-2.5">
            <h2 :id="headingId" class="truncate text-sm font-semibold text-highlighted">{{ metric.label }}</h2>
            <div v-if="$slots.actions" class="-mr-2 flex shrink-0 items-center gap-0.5">
                <slot name="actions" />
            </div>
        </header>

        <div v-if="visualization === 'stat' && metric.stat" class="px-4 pt-1 pb-4">
            <div class="font-semibold text-highlighted tabular-nums" :class="compact ? 'text-xl' : 'text-3xl'">
                {{ statValue(metric.stat) }}
            </div>
            <div class="mt-1 flex items-center gap-1.5 text-xs text-muted">
                <UIcon :name="statChange(metric.stat).icon" class="size-3.5 shrink-0" />
                {{ statChange(metric.stat).text }}
            </div>
        </div>

        <div v-else-if="chartType && metric.chart" class="px-4 pt-2 pb-4">
            <UChart
                :type="chartType"
                :data="metric.chart.rows"
                :index="metric.chart.index"
                :categories="metric.chart.categories"
                :stacked="metric.chart.stacked"
                :height="chartHeight"
                :format="formatNumber"
                :aria-label="metric.label"
                :aria-description="metric.summary"
            />
        </div>

        <div v-else-if="visualization === 'table' && metric.table" class="mt-2 min-w-0 border-t border-default">
            <UTable
                :data="metric.table.rows"
                :columns="columns"
                :ui="{ th: 'py-2 text-xs', td: compact ? 'py-1.5 text-xs' : 'py-2' }"
                :aria-label="metric.label"
            />
        </div>
    </section>
</template>
