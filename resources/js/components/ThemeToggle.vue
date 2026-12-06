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
                <Transition
                    enter-active-class="animate-[theme-icon-in_350ms_var(--ease-out)]"
                    leave-active-class="animate-[theme-icon-out_350ms_var(--ease-out)]"
                >
                    <UIcon
                        :key="dark ? 'moon' : 'sun'"
                        :name="dark ? 'i-lucide-moon' : 'i-lucide-sun'"
                        class="absolute inset-0 size-4"
                    />
                </Transition>
            </span>
        </UButton>
    </UTooltip>
</template>
