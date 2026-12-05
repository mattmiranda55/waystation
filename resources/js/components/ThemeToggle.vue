<script setup lang="ts">
import { Monitor, Moon, Sun } from 'lucide-vue-next';

import { type ThemeMode, useTheme } from '@/composables/useTheme';

const { mode, setMode } = useTheme();

const options: { value: ThemeMode; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'Light', icon: Sun },
    { value: 'dark', label: 'Dark', icon: Moon },
    { value: 'system', label: 'System', icon: Monitor },
];
</script>

<template>
    <div class="flex rounded-md border border-line bg-subtle p-0.5" role="radiogroup" aria-label="Theme">
        <button
            v-for="option in options"
            :key="option.value"
            type="button"
            role="radio"
            :aria-checked="mode === option.value"
            :title="option.label"
            class="flex flex-1 items-center justify-center rounded-[5px] py-1 text-muted transition hover:text-ink"
            :class="mode === option.value && 'bg-panel text-ink shadow-xs'"
            @click="setMode(option.value)"
        >
            <component :is="option.icon" class="size-3.5" />
            <span class="sr-only">{{ option.label }}</span>
        </button>
    </div>
</template>
