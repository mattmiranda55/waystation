<script setup lang="ts">
defineProps<{ title: string; description?: string; stacked?: boolean }>();
</script>

<template>
    <section v-if="stacked" class="border-t border-default py-6 first:border-t-0 first:pt-0">
        <div class="mb-4 flex flex-wrap items-end justify-between gap-3">
            <div class="min-w-0">
                <h2 class="text-sm font-semibold text-highlighted">{{ title }}</h2>
                <p v-if="description" class="mt-1 text-sm text-muted">{{ description }}</p>
            </div>
            <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
                <slot name="actions" />
            </div>
        </div>
        <slot />
    </section>
    <section
        v-else
        class="grid grid-cols-1 gap-4 border-t border-default py-6 first:border-t-0 first:pt-0 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] lg:gap-10"
    >
        <div>
            <h2 class="text-sm font-semibold text-highlighted">{{ title }}</h2>
            <p v-if="description" class="mt-1 text-sm text-muted">{{ description }}</p>
            <div v-if="$slots.actions" class="mt-3 flex flex-wrap items-center gap-2"><slot name="actions" /></div>
            <div v-if="$slots.aside" class="mt-3"><slot name="aside" /></div>
        </div>
        <div class="min-w-0">
            <slot />
        </div>
    </section>
</template>
