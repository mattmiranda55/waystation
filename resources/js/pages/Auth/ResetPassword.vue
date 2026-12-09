<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, useForm } from '@inertiajs/vue3';

import AuthShell from '@/components/AuthShell.vue';
import PasswordInput from '@/components/PasswordInput.vue';

const props = defineProps<{ token: string; email: string; expired: boolean }>();

const form = useForm({ token: props.token, email: props.email, password: '', password_confirmation: '' });

function validate(): FormError[] {
    const errors: FormError[] = [];
    if (form.password.length < 12) {
        errors.push({ name: 'password', message: 'Use at least 12 characters.' });
    }
    if (form.password_confirmation !== form.password) {
        errors.push({ name: 'password_confirmation', message: "Passwords don't match." });
    }
    return errors;
}

function submit() {
    form.post('/reset-password');
}
</script>

<template>
    <Head :title="props.expired ? 'Reset link expired' : 'Set a new password'" />

    <AuthShell v-if="props.expired" title="This reset link has expired">
        <UButton label="Send a new link" to="/forgot-password" size="lg" block />
        <template #footer>
            <Link href="/login" class="text-primary hover:underline">Back to sign in</Link>
        </template>
    </AuthShell>

    <AuthShell v-else title="Set a new password" :description="props.email">
        <UAlert
            v-if="form.errors.email"
            color="error"
            variant="subtle"
            icon="i-lucide-circle-alert"
            :title="form.errors.email"
        />
        <UForm :state="form" :validate="validate" :validate-on="[]" class="flex flex-col gap-4" @submit="submit">
            <input type="email" :value="props.email" autocomplete="username" hidden />
            <UFormField
                label="New password"
                name="password"
                help="At least 12 characters."
                :error="form.errors.password"
            >
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm new password" name="password_confirmation">
                <PasswordInput v-model="form.password_confirmation" autocomplete="new-password" />
            </UFormField>
            <UButton type="submit" label="Save password" size="lg" block :loading="form.processing" />
        </UForm>
    </AuthShell>
</template>
