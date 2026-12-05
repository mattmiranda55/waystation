<script setup lang="ts">
import { ref } from 'vue';

const props = withDefaults(defineProps<{ value: string; label?: string }>(), { label: 'Copy' });

const copied = ref(false);

async function copy() {
    await navigator.clipboard.writeText(props.value);
    copied.value = true;
    setTimeout(() => (copied.value = false), 1500);
}
</script>

<template>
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
</template>
