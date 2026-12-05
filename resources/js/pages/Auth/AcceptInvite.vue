<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';
import MicrosoftButton from '@/components/MicrosoftButton.vue';
import PasswordInput from '@/components/PasswordInput.vue';

const props = defineProps<{
    organization: string;
    microsoftEnabled: boolean;
    passwordEnabled: boolean;
    expired: boolean;
    invite: { email: string; name: string; role: 'admin' | 'manager' | 'member'; invited_by: string };
}>();

const roles = { admin: 'an admin', manager: 'a manager', member: 'a member' };

const toast = useToast();
const form = ref({ name: props.invite.name, password: '', confirm: '' });
const saving = ref(false);

function validate(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter your name.' });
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
        toast.add({ title: `Welcome to ${props.organization}`, color: 'success' });
        router.visit('/contacts');
    }, 400);
}
</script>

<template>
    <Head :title="props.expired ? 'Invite expired' : `Join ${organization}`" />

    <AuthShell
        v-if="props.expired"
        title="This invite has expired"
        :description="`Invites work for 7 days. Ask ${invite.invited_by} or another admin at ${organization} to send a new one.`"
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

        <div v-if="microsoftEnabled" class="flex flex-col gap-2">
            <MicrosoftButton label="Continue with Microsoft" />
            <p class="text-xs text-muted">Sign in as {{ invite.email }}. You won't need a Waystation password.</p>
        </div>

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
            <UFormField label="Your name" name="name">
                <UInput v-model="form.name" autocomplete="name" size="lg" class="w-full" />
            </UFormField>
            <UFormField label="Password" name="password" help="At least 12 characters.">
                <PasswordInput v-model="form.password" autocomplete="new-password" />
            </UFormField>
            <UFormField label="Confirm password" name="confirm">
                <PasswordInput v-model="form.confirm" autocomplete="new-password" />
            </UFormField>
            <UButton type="submit" label="Create account" size="lg" block :loading="saving" />
        </UForm>

        <template #footer>
            Already have an account? <Link href="/login" class="text-primary hover:underline">Sign in</Link>
        </template>
    </AuthShell>
</template>
