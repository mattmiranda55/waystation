<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';

defineProps<{ organization: string; microsoftEnabled: boolean }>();

const form = ref({ email: '' });
const sending = ref(false);
const sentTo = ref('');

function validate(state: typeof form.value): FormError[] {
    return state.email.includes('@') ? [] : [{ name: 'email', message: 'Enter the email you sign in with.' }];
}

function submit() {
    sending.value = true;
    setTimeout(() => {
        sending.value = false;
        sentTo.value = form.value.email;
    }, 400);
}
</script>

<template>
    <Head title="Reset your password" />

    <AuthShell
        :title="sentTo ? 'Check your email' : 'Reset your password'"
        :description="sentTo ? undefined : 'We\'ll email you a link to set a new one.'"
    >
        <div v-if="sentTo" role="status" class="flex flex-col gap-4 text-sm">
            <p class="text-default">
                If an account uses <span class="font-medium break-all text-highlighted">{{ sentTo }}</span>, we sent it
                a link to reset the password. The link works for 60 minutes.
            </p>
            <p class="text-muted">
                Nothing in a few minutes? Check spam, or
                <button type="button" class="text-primary hover:underline" @click="sentTo = ''">
                    try another email</button
                >.
            </p>
            <UButton label="Back to sign in" to="/login" color="neutral" variant="outline" size="lg" block />
        </div>

        <UForm v-else :state="form" :validate="validate" :validate-on="[]" class="flex flex-col gap-4" @submit="submit">
            <UFormField label="Email" name="email">
                <UInput
                    v-model="form.email"
                    type="email"
                    autocomplete="username"
                    autocapitalize="off"
                    spellcheck="false"
                    placeholder="you@company.com"
                    size="lg"
                    class="w-full"
                />
            </UFormField>
            <UButton type="submit" label="Send reset link" size="lg" block :loading="sending" />
        </UForm>

        <template #footer>
            <p v-if="microsoftEnabled">If you sign in with Microsoft, reset your password with Microsoft instead.</p>
            <p v-if="!sentTo" :class="microsoftEnabled && 'mt-2'">
                <Link href="/login" class="text-primary hover:underline">Back to sign in</Link>
            </p>
        </template>
    </AuthShell>
</template>
