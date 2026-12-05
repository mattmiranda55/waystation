<script setup lang="ts" generic="T">
import type { Column } from '@tanstack/vue-table';
import { computed } from 'vue';

const props = defineProps<{ column: Column<T>; label: string }>();

const icon = computed(() => {
    const sorted = props.column.getIsSorted();
    if (sorted === 'asc') {
        return 'i-lucide-arrow-up-narrow-wide';
    }
    if (sorted === 'desc') {
        return 'i-lucide-arrow-down-wide-narrow';
    }

    return 'i-lucide-arrow-up-down';
});
</script>

<template>
    <UButton
        color="neutral"
        variant="ghost"
        size="xs"
        :label="label"
        :trailing-icon="icon"
        class="-mx-2 font-medium text-muted data-[sorted=true]:text-highlighted"
        :data-sorted="!!column.getIsSorted()"
        @click="column.toggleSorting(column.getIsSorted() === 'asc')"
    />
</template>
