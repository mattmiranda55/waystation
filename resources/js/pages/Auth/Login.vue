<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';

defineProps<{ organization: string; microsoftEnabled: boolean; passwordEnabled: boolean }>();

const form = ref({ email: '', password: '', remember: true });
const showPassword = ref(false);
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

    <div class="flex min-h-screen flex-col items-center justify-center bg-canvas px-4 py-12">
        <main class="w-full max-w-sm">
            <div class="mb-8 flex flex-col items-center gap-4 text-center">
                <AppLogo :size="36" class="text-lg" />
                <div>
                    <h1 class="text-xl font-semibold tracking-tight text-highlighted">Sign in</h1>
                    <p class="mt-1 text-sm text-muted">{{ organization }}</p>
                </div>
            </div>

            <div class="flex flex-col gap-5 rounded-lg border border-default bg-default p-6 shadow-xs">
                <UButton
                    v-if="microsoftEnabled"
                    label="Sign in with Microsoft"
                    color="neutral"
                    variant="outline"
                    size="lg"
                    block
                >
                    <template #leading>
                        <svg viewBox="0 0 21 21" class="size-4" aria-hidden="true">
                            <rect x="1" y="1" width="9" height="9" fill="#F25022" />
                            <rect x="11" y="1" width="9" height="9" fill="#7FBA00" />
                            <rect x="1" y="11" width="9" height="9" fill="#00A4EF" />
                            <rect x="11" y="11" width="9" height="9" fill="#FFB900" />
                        </svg>
                    </template>
                </UButton>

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
                            <Link href="/login" class="text-xs text-primary hover:underline">Forgot password?</Link>
                        </template>
                        <UInput
                            v-model="form.password"
                            :type="showPassword ? 'text' : 'password'"
                            autocomplete="current-password"
                            size="lg"
                            class="w-full"
                            :ui="{ trailing: 'pe-1' }"
                        >
                            <template #trailing>
                                <UButton
                                    color="neutral"
                                    variant="link"
                                    size="sm"
                                    :icon="showPassword ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                                    :aria-label="showPassword ? 'Hide password' : 'Show password'"
                                    :aria-pressed="showPassword"
                                    @click="showPassword = !showPassword"
                                />
                            </template>
                        </UInput>
                    </UFormField>
                    <UCheckbox v-model="form.remember" label="Keep me signed in" />
                    <UButton type="submit" label="Sign in" size="lg" block loading-auto />
                </UForm>
            </div>

            <p class="mt-6 text-center text-xs text-muted">
                No account yet? Ask an admin at {{ organization }} to invite you.
            </p>
        </main>
    </div>
</template>
