<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue';

const props = withDefaults(defineProps<{ value: string; label?: string }>(), { label: 'Copy' });

const copied = ref(false);
let timer: ReturnType<typeof setTimeout>;

async function copy() {
    await navigator.clipboard.writeText(props.value);
    copied.value = true;
    clearTimeout(timer);
    timer = setTimeout(() => (copied.value = false), 1500);
}

onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
    <span class="inline-flex">
        <UTooltip :text="copied ? 'Copied' : props.label">
            <UButton
                :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="props.label"
                @click="copy"
            />
        </UTooltip>
        <span class="sr-only" aria-live="polite">{{ copied ? 'Copied' : '' }}</span>
    </span>
</template>
