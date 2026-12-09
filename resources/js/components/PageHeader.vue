<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

defineProps<{
    title: string;
    description?: string | null;
    back?: { href: string; label: string };
}>();
</script>

<template>
    <header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div class="min-w-0">
            <Link
                v-if="back"
                :href="back.href"
                class="mb-2 inline-flex items-center gap-1 text-sm text-muted hover:text-highlighted"
            >
                <UIcon name="i-lucide-chevron-left" class="size-4" />
                {{ back.label }}
            </Link>
            <div class="flex flex-wrap items-center gap-3">
                <h1 class="truncate text-2xl font-semibold tracking-tight text-highlighted">
                    {{ title }}
                </h1>
                <slot name="badges" />
            </div>
            <p v-if="description" class="mt-1 text-sm text-muted">
                {{ description }}
            </p>
            <slot name="meta" />
        </div>
        <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2">
            <slot name="actions" />
        </div>
    </header>
</template>
