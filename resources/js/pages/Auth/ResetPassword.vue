<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';
import PasswordInput from '@/components/PasswordInput.vue';

const props = defineProps<{ email: string; expired: boolean }>();

const toast = useToast();
const form = ref({ password: '', confirm: '' });
const saving = ref(false);

function validate(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (state.password.length < 12) {
        errors.push({ name: 'password', message: 'Use at least 12 characters.' });
    }
    if (state.confirm !== state.password) {
        errors.push({ name: 'confirm', message: "Passwords don't match." });
    }
    return errors;
}

function submit() {
    saving.value = true;
    setTimeout(() => {
        toast.add({ title: 'Password changed', description: 'Sign in with your new password.', color: 'success' });
        router.visit('/login');
    }, 400);
}
</script>

<template>
    <Head :title="props.expired ? 'Reset link expired' : 'Set a new password'" />

    <AuthShell
        v-if="props.expired"
        title="This reset link has expired"
        description="Links work for 60 minutes and only once."
    >
        <UButton label="Send a new link" to="/forgot-password" size="lg" block />
        <template #footer>
            <Link href="/login" class="text-primary hover:underline">Back to sign in</Link>
        </template>
    </AuthShell>

    <AuthShell v-else title="Set a new password" :description="props.email">
        <UForm :state="form" :validate="validate" :validate-on="[]" class="flex flex-col gap-4" @submit="submit">
            <input type="email" :value="props.email" autocomplete="username" hidden />
            <UFormField label="New password" name="password" help="At least 12 characters.">
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm new password" name="confirm">
                <PasswordInput v-model="form.confirm" autocomplete="new-password" />
            </UFormField>
            <UButton type="submit" label="Save password" size="lg" block :loading="saving" />
        </UForm>
        <template #footer>Saving signs you out on every other device.</template>
    </AuthShell>
</template>
