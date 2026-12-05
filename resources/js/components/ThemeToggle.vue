<script setup lang="ts">
import { useColorMode } from '@vueuse/core';
import { computed } from 'vue';

defineProps<{ compact?: boolean }>();

const { store } = useColorMode();

const options = [
    { value: 'light', label: 'Light', icon: 'i-lucide-sun' },
    { value: 'dark', label: 'Dark', icon: 'i-lucide-moon' },
    { value: 'auto', label: 'System', icon: 'i-lucide-monitor' },
] as const;

const current = computed(() => options.find((option) => option.value === store.value) as (typeof options)[number]);

function next() {
    const index = options.findIndex((option) => option.value === store.value);
    store.value = options[(index + 1) % options.length].value;
}
</script>

<template>
    <UTooltip v-if="compact" :text="`Theme: ${current.label}`" :content="{ side: 'right' }">
        <UButton
            :icon="current.icon"
            color="neutral"
            variant="ghost"
            size="sm"
            :aria-label="`Theme: ${current.label}. Switch theme`"
            @click="next"
        />
    </UTooltip>
    <div v-else class="flex rounded-md border border-default bg-elevated p-0.5" role="group" aria-label="Theme">
        <button
            v-for="option in options"
            :key="option.value"
            type="button"
            :aria-pressed="store === option.value"
            :title="option.label"
            class="flex flex-1 items-center justify-center rounded-sm py-1.5 text-muted transition-colors hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary"
            :class="store === option.value && 'bg-default text-highlighted shadow-xs'"
            @click="store = option.value"
        >
            <UIcon :name="option.icon" class="size-3.5" />
            <span class="sr-only">{{ option.label }}</span>
        </button>
    </div>
</template>
