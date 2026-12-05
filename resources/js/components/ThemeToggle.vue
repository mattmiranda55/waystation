<script setup lang="ts">
import { useColorMode } from '@vueuse/core';

const { store } = useColorMode();

const options = [
    { value: 'light', label: 'Light', icon: 'i-lucide-sun' },
    { value: 'dark', label: 'Dark', icon: 'i-lucide-moon' },
    { value: 'auto', label: 'System', icon: 'i-lucide-monitor' },
] as const;
</script>

<template>
    <div class="flex rounded-md border border-default bg-elevated p-0.5" role="radiogroup" aria-label="Theme">
        <button
            v-for="option in options"
            :key="option.value"
            type="button"
            role="radio"
            :aria-checked="store === option.value"
            :title="option.label"
            class="flex flex-1 items-center justify-center rounded-[5px] py-1 text-muted transition hover:text-highlighted"
            :class="store === option.value && 'bg-default text-highlighted shadow-xs'"
            @click="store = option.value"
        >
            <UIcon :name="option.icon" class="size-3.5" />
            <span class="sr-only">{{ option.label }}</span>
        </button>
    </div>
</template>
