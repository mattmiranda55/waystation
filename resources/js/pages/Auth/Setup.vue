<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, useForm } from '@inertiajs/vue3';

import AuthShell from '@/components/AuthShell.vue';
import PasswordInput from '@/components/PasswordInput.vue';

const timezones = Intl.supportedValuesOf('timeZone');

const form = useForm({
    code: '',
    organization: '',
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    name: '',
    email: '',
    password: '',
    password_confirmation: '',
});

function validate(): FormError[] {
    const errors: FormError[] = [];
    if (form.code.trim() === '') {
        errors.push({ name: 'code', message: 'Enter the setup code from the server log.' });
    }
    if (form.organization.trim() === '') {
        errors.push({ name: 'organization', message: 'Enter your company name.' });
    }
    if (form.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter your name.' });
    }
    if (!form.email.includes('@')) {
        errors.push({ name: 'email', message: 'Enter a valid email address.' });
    }
    if (form.password.length < 12) {
        errors.push({ name: 'password', message: 'Use at least 12 characters.' });
    }
    if (form.password_confirmation !== form.password) {
        errors.push({ name: 'password_confirmation', message: "Passwords don't match." });
    }
    return errors;
}

function submit() {
    form.post('/setup');
}
</script>

<template>
    <Head title="Set up Waystation" />

    <AuthShell title="Set up Waystation">
        <UForm :state="form" :validate="validate" :validate-on="[]" class="flex flex-col gap-4" @submit="submit">
            <UFormField label="Setup code" name="code" help="Find it in the server log." :error="form.errors.code">
                <UInput
                    v-model="form.code"
                    autocomplete="one-time-code"
                    autocapitalize="off"
                    spellcheck="false"
                    placeholder="XXXX-XXXX-XXXX"
                    size="lg"
                    class="w-full"
                    :ui="{ base: 'font-mono' }"
                />
            </UFormField>

            <USeparator label="Organization" class="mt-2" />

            <UFormField label="Company name" name="organization" :error="form.errors.organization">
                <UInput v-model="form.organization" autocomplete="organization" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Timezone" name="timezone" :error="form.errors.timezone">
                <USelectMenu v-model="form.timezone" :items="timezones" size="lg" class="w-full" />
            </UFormField>

            <USeparator label="Your account" class="mt-2" />

            <UFormField label="Your name" name="name" :error="form.errors.name">
                <UInput v-model="form.name" autocomplete="name" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Work email" name="email" :error="form.errors.email">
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
            <UFormField label="Password" name="password" help="At least 12 characters." :error="form.errors.password">
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm password" name="password_confirmation">
                <PasswordInput v-model="form.password_confirmation" autocomplete="new-password" />
            </UFormField>

            <UButton
                type="submit"
                label="Create admin account"
                size="lg"
                block
                class="mt-2"
                :loading="form.processing"
            />
        </UForm>
    </AuthShell>
</template>
