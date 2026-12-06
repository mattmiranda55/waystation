<script setup lang="ts">
import { useColorMode } from '@vueuse/core';
import { computed } from 'vue';

const { store, state } = useColorMode();

const dark = computed(() => state.value === 'dark');
const label = computed(() => (dark.value ? 'Switch to light mode' : 'Switch to dark mode'));

// Toggling saves an explicit choice, so the theme stops following the OS from then on.
const toggle = () => (store.value = dark.value ? 'light' : 'dark');
</script>

<template>
    <UTooltip :text="label">
        <UButton color="neutral" variant="ghost" size="sm" square :aria-label="label" @click="toggle">
            <span class="relative block size-4">
                <UIcon
                    name="i-lucide-sun"
                    class="absolute inset-0 size-4 transition-[transform,opacity] duration-300"
                    :class="dark ? 'scale-50 rotate-90 opacity-0' : 'scale-100 rotate-0 opacity-100'"
                />
                <UIcon
                    name="i-lucide-moon"
                    class="absolute inset-0 size-4 transition-[transform,opacity] duration-300"
                    :class="dark ? 'scale-100 rotate-0 opacity-100' : 'scale-50 -rotate-90 opacity-0'"
                />
            </span>
        </UButton>
    </UTooltip>
</template>
