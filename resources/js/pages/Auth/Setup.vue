<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';
import PasswordInput from '@/components/PasswordInput.vue';

const props = defineProps<{ timezones: string[]; detectedTimezone: string }>();

const toast = useToast();
const form = ref({
    code: '',
    organization: '',
    timezone: props.detectedTimezone,
    name: '',
    email: '',
    password: '',
    confirm: '',
});
const saving = ref(false);

function validate(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (state.code.trim() === '') {
        errors.push({ name: 'code', message: 'Enter the setup code from the server log.' });
    }
    if (state.organization.trim() === '') {
        errors.push({ name: 'organization', message: 'Enter your company name.' });
    }
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter your name.' });
    }
    if (!state.email.includes('@')) {
        errors.push({ name: 'email', message: 'Enter a valid email address.' });
    }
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
        toast.add({
            title: 'Admin account created',
            description: 'Next, set up a sending domain so campaigns can go out.',
            color: 'success',
        });
        router.visit('/settings/email-sending');
    }, 400);
}
</script>

<template>
    <Head title="Set up Waystation" />

    <AuthShell title="Set up Waystation" description="Create the first admin account for this install.">
        <UForm :state="form" :validate="validate" :validate-on="[]" class="flex flex-col gap-4" @submit="submit">
            <UFormField
                label="Setup code"
                name="code"
                help="Printed in the server log the first time Waystation starts. It stops working once setup is done."
            >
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

            <UFormField label="Company name" name="organization" help="Shown on the sign-in page and in emails.">
                <UInput v-model="form.organization" autocomplete="organization" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Timezone" name="timezone" help="Campaigns are scheduled in this timezone.">
                <USelectMenu v-model="form.timezone" :items="timezones" size="lg" class="w-full" />
            </UFormField>

            <USeparator label="Your account" class="mt-2" />

            <UFormField label="Your name" name="name">
                <UInput v-model="form.name" autocomplete="name" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Work email" name="email">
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
            <UFormField label="Password" name="password" help="At least 12 characters.">
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm password" name="confirm">
                <PasswordInput v-model="form.confirm" autocomplete="new-password" />
            </UFormField>

            <UButton type="submit" label="Create admin account" size="lg" block class="mt-2" :loading="saving" />
        </UForm>

        <template #footer>Microsoft sign-in can be turned on in Settings once you're in.</template>
    </AuthShell>
</template>
