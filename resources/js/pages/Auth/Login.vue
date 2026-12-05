<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';
import MicrosoftButton from '@/components/MicrosoftButton.vue';
import PasswordInput from '@/components/PasswordInput.vue';

defineProps<{ organization: string; microsoftEnabled: boolean; passwordEnabled: boolean }>();

const form = ref({ email: '', password: '', remember: true });
const error = ref('');

function validate(state: Partial<typeof form.value>): FormError[] {
    const errors: FormError[] = [];
    if (!state.email) {
        errors.push({ name: 'email', message: 'Enter your email.' });
    }
    if (!state.password) {
        errors.push({ name: 'password', message: 'Enter your password.' });
    }

    return errors;
}

function submit() {
    error.value = '';
    router.visit('/contacts');
}
</script>

<template>
    <Head title="Sign in" />

    <AuthShell title="Sign in" :description="organization">
        <MicrosoftButton v-if="microsoftEnabled" label="Sign in with Microsoft" />

        <USeparator v-if="microsoftEnabled && passwordEnabled" label="or" />

        <div role="alert" aria-live="assertive" class="contents">
            <UAlert
                v-if="error"
                color="error"
                variant="subtle"
                icon="i-lucide-circle-alert"
                :title="error"
                description="Check both and try again, or reset your password."
            />
        </div>

        <UForm
            v-if="passwordEnabled"
            :state="form"
            :validate="validate"
            :validate-on="[]"
            class="flex flex-col gap-4"
            @submit="submit"
        >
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
            <UFormField label="Password" name="password">
                <template #hint>
                    <Link href="/forgot-password" class="text-xs text-primary hover:underline">Forgot password?</Link>
                </template>
                <PasswordInput v-model="form.password" autocomplete="current-password" />
            </UFormField>
            <UCheckbox v-model="form.remember" label="Keep me signed in" />
            <UButton type="submit" label="Sign in" size="lg" block loading-auto />
        </UForm>

        <template #footer>No account yet? Ask an admin at {{ organization }} to invite you.</template>
    </AuthShell>
</template>
