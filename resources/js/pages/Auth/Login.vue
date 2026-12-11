<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, useForm } from '@inertiajs/vue3';

import AuthShell from '@/components/AuthShell.vue';
import MicrosoftButton from '@/components/MicrosoftButton.vue';
import PasswordInput from '@/components/PasswordInput.vue';

defineProps<{ organization: string; microsoftEnabled: boolean; passwordEnabled: boolean }>();

const form = useForm({ email: '', password: '', remember: true });

function validate(): FormError[] {
    const errors: FormError[] = [];
    if (!form.email) {
        errors.push({ name: 'email', message: 'Enter your email.' });
    }
    if (!form.password) {
        errors.push({ name: 'password', message: 'Enter your password.' });
    }

    return errors;
}

function submit() {
    form.post('/login', { onFinish: () => form.reset('password') });
}
</script>

<template>
    <Head title="Sign in" />

    <AuthShell title="Sign in" :description="organization">
        <MicrosoftButton v-if="microsoftEnabled" label="Sign in with Microsoft" to="/auth/microsoft/redirect" />

        <USeparator v-if="microsoftEnabled && passwordEnabled" label="or" />

        <UForm
            v-if="passwordEnabled"
            :state="form"
            :validate="validate"
            :validate-on="[]"
            class="flex flex-col gap-4"
            @submit="submit"
        >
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
            <UFormField label="Password" name="password" :error="form.errors.password">
                <template #hint>
                    <Link href="/forgot-password" class="text-xs text-primary hover:underline">Forgot password?</Link>
                </template>
                <PasswordInput v-model="form.password" autocomplete="current-password" />
            </UFormField>
            <UCheckbox v-model="form.remember" label="Keep me signed in" />
            <UButton type="submit" label="Sign in" size="lg" block :loading="form.processing" />
        </UForm>

        <template #footer>No account yet? Ask an admin at {{ organization }} to invite you.</template>
    </AuthShell>
</template>
