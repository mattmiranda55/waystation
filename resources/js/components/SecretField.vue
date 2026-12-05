<script setup lang="ts">
import { computed, ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';

const props = defineProps<{ value: string; label: string }>();

const revealed = ref(false);
const shown = computed(() => (revealed.value ? props.value : '•'.repeat(24)));
</script>

<template>
    <div class="flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
        <code class="min-w-0 flex-1 truncate font-mono text-xs text-default" translate="no">{{ shown }}</code>
        <UTooltip :text="revealed ? `Hide ${label.toLowerCase()}` : `Show ${label.toLowerCase()}`">
            <UButton
                :icon="revealed ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="revealed ? `Hide ${label.toLowerCase()}` : `Show ${label.toLowerCase()}`"
                :aria-pressed="revealed"
                @click="revealed = !revealed"
            />
        </UTooltip>
        <CopyTextButton :value="value" :label="`Copy ${label.toLowerCase()}`" />
    </div>
</template>
