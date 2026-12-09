<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';

const form = useForm({ email: '' });
const sentTo = ref('');

function validate(): FormError[] {
    return form.email.includes('@') ? [] : [{ name: 'email', message: 'Enter the email you sign in with.' }];
}

function submit() {
    form.post('/forgot-password', {
        preserveState: true,
        onSuccess: () => {
            sentTo.value = form.email;
        },
    });
}
</script>

<template>
    <Head title="Reset your password" />

    <AuthShell :title="sentTo ? 'Check your email' : 'Reset your password'">
        <div v-if="sentTo" role="status" class="flex flex-col gap-4 text-sm">
            <p class="text-default">
                If an account uses <span class="font-medium break-all text-highlighted">{{ sentTo }}</span>, we sent it
                a link to reset the password.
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
            <UFormField label="Email" name="email" :error="form.errors.email">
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
            <UButton type="submit" label="Send reset link" size="lg" block :loading="form.processing" />
        </UForm>

        <template v-if="!sentTo" #footer>
            <Link href="/login" class="text-primary hover:underline">Back to sign in</Link>
        </template>
    </AuthShell>
</template>
