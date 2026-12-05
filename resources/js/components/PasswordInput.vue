<script setup lang="ts">
import { ref } from 'vue';

defineProps<{ autocomplete: 'current-password' | 'new-password' }>();

const model = defineModel<string>({ required: true });
const visible = ref(false);
</script>

<template>
    <UInput
        v-model="model"
        :type="visible ? 'text' : 'password'"
        :autocomplete="autocomplete"
        size="lg"
        class="w-full"
        :ui="{ trailing: 'pe-1' }"
    >
        <template #trailing>
            <UButton
                color="neutral"
                variant="link"
                size="sm"
                :icon="visible ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                :aria-label="visible ? 'Hide password' : 'Show password'"
                :aria-pressed="visible"
                @click="visible = !visible"
            />
        </template>
    </UInput>
</template>
