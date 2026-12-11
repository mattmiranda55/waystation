<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, useForm, usePage } from '@inertiajs/vue3';

import AuthShell from '@/components/AuthShell.vue';
import MicrosoftButton from '@/components/MicrosoftButton.vue';
import PasswordInput from '@/components/PasswordInput.vue';
import type { Role } from '@/types';

const props = defineProps<{
    organization: string;
    microsoftEnabled: boolean;
    passwordEnabled: boolean;
    expired: boolean;
    invite: { email: string; name: string; role: Role; invited_by: string };
}>();

const roles: Record<Role, string> = {
    admin: 'an admin',
    manager: 'a manager',
    marketing: 'a marketer',
    member: 'a member',
};

const page = usePage();
const form = useForm({ name: props.invite.name, password: '', password_confirmation: '' });

function validate(): FormError[] {
    const errors: FormError[] = [];
    if (form.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter your name.' });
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
    form.post(page.url, { onFinish: () => form.reset('password', 'password_confirmation') });
}
</script>

<template>
    <Head :title="props.expired ? 'Invite expired' : `Join ${organization}`" />

    <AuthShell
        v-if="props.expired"
        title="This invite has expired"
        :description="`Ask ${invite.invited_by} or another admin at ${organization} to send a new one.`"
    >
        <UButton label="Go to sign in" to="/login" color="neutral" variant="outline" size="lg" block />
    </AuthShell>

    <AuthShell
        v-else
        :title="`Join ${organization}`"
        :description="`${invite.invited_by} invited you as ${roles[invite.role]}.`"
    >
        <div class="rounded-md bg-elevated px-3 py-2 text-sm">
            <span class="text-muted">Invite for </span>
            <span class="font-medium break-all text-highlighted">{{ invite.email }}</span>
        </div>

        <MicrosoftButton v-if="microsoftEnabled" label="Continue with Microsoft" :to="`${page.url}/microsoft`" />

        <USeparator v-if="microsoftEnabled && passwordEnabled" label="or set a password" />

        <UForm
            v-if="passwordEnabled"
            :state="form"
            :validate="validate"
            :validate-on="[]"
            class="flex flex-col gap-4"
            @submit="submit"
        >
            <input type="email" :value="invite.email" autocomplete="username" hidden />
            <UFormField label="Your name" name="name" :error="form.errors.name">
                <UInput v-model="form.name" autocomplete="name" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Password" name="password" help="At least 12 characters." :error="form.errors.password">
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm password" name="password_confirmation">
                <PasswordInput v-model="form.password_confirmation" autocomplete="new-password" />
            </UFormField>
            <UButton type="submit" label="Create account" size="lg" block :loading="form.processing" />
        </UForm>

        <template #footer>
            Already have an account? <Link href="/login" class="text-primary hover:underline">Sign in</Link>
        </template>
    </AuthShell>
</template>
