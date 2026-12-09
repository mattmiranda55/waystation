<script setup lang="ts">
import { ref } from 'vue';

import { readEmails } from '@/lib/csv';

const emit = defineEmits<{ emails: [emails: string[]] }>();

const input = ref<HTMLInputElement>();
const reading = ref(false);
const toast = useToast();

async function read(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];
    target.value = '';
    if (!file) {
        return;
    }

    reading.value = true;
    const emails = await readEmails(file);
    reading.value = false;
    if (!emails.length) {
        toast.add({ title: `No email addresses found in ${file.name}`, color: 'error' });
        return;
    }
    emit('emails', emails);
}
</script>

<template>
    <input ref="input" type="file" accept=".csv,.txt,text/csv,text/plain" class="hidden" @change="read" />
    <UButton
        label="Upload a CSV instead"
        icon="i-lucide-file-up"
        color="neutral"
        variant="link"
        class="self-start px-0"
        :loading="reading"
        @click="input?.click()"
    />
</template>
