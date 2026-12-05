<script setup lang="ts">
defineProps<{ label: string; value: string; hint?: string; trend?: number[]; swatch?: string }>();
</script>

<template>
    <div class="rounded-md border border-default bg-default px-4 py-3">
        <div class="flex items-center gap-2 text-[13px] text-muted">
            <span v-if="swatch" class="size-2 rounded-sm" :class="swatch" />
            {{ label }}
        </div>
        <div class="mt-1.5 text-2xl font-semibold text-highlighted tabular-nums">{{ value }}</div>
        <div v-if="hint" class="mt-0.5 text-xs text-muted">{{ hint }}</div>
        <div v-if="trend" class="mt-2 flex h-6 items-end gap-0.5" aria-hidden="true">
            <span
                v-for="(point, index) in trend"
                :key="index"
                class="flex-1 rounded-[1px] bg-primary"
                :class="index === trend.length - 1 ? 'opacity-100' : 'opacity-30'"
                :style="{ height: `${Math.max(point, 4)}%` }"
            />
        </div>
    </div>
</template>
