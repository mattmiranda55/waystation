<script setup lang="ts">
import type { FormError, FormErrorEvent } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';

type FieldType = 'email' | 'text' | 'dropdown' | 'number' | 'date' | 'checkbox';

interface PublicField {
    key: string;
    label: string;
    type: FieldType;
    placeholder: string;
    required: boolean;
    options: string[];
}

const props = defineProps<{
    organization: { name: string; website: string };
    form: {
        id: number;
        heading: string;
        fields: PublicField[];
        consents: { subscription_type_id: number; label: string }[];
        submit_label: string;
        success_message: string;
    };
}>();

const inputFields = props.form.fields.filter((field) => field.type !== 'checkbox');
const values = ref(Object.fromEntries(inputFields.map((field) => [field.key, ''])));
const checkboxFields = props.form.fields.filter((field) => field.type === 'checkbox');
const checks = ref(Object.fromEntries(checkboxFields.map((field) => [field.key, false])));
const consents = ref(Object.fromEntries(props.form.consents.map((consent) => [consent.subscription_type_id, false])));

const submitting = ref(false);
const submitted = ref(false);

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function validate(state: typeof values.value): FormError[] {
    const errors: FormError[] = [];
    for (const field of props.form.fields) {
        if (field.type === 'checkbox') {
            if (field.required && !checks.value[field.key]) {
                errors.push({ name: field.key, message: 'Check this box to continue.' });
            }
            continue;
        }
        const value = state[field.key].trim();
        if (field.required && value === '') {
            errors.push({ name: field.key, message: `Enter your ${field.label.toLowerCase()}.` });
        } else if (field.type === 'email' && value !== '' && !emailPattern.test(value)) {
            errors.push({ name: field.key, message: 'Enter a full email address, like name@company.com.' });
        }
    }

    return errors;
}

function onError(event: FormErrorEvent) {
    const first = event.errors[0];
    if (first && first.id) {
        document.getElementById(first.id)?.focus();
    }
}

function submit() {
    submitting.value = true;
    setTimeout(() => {
        submitting.value = false;
        submitted.value = true;
    }, 400);
}
</script>

<template>
    <Head :title="form.heading ? `${form.heading} | ${organization.name}` : organization.name" />

    <div class="flex min-h-screen flex-col items-center bg-canvas px-4 py-12 sm:py-20">
        <main class="w-full max-w-lg">
            <p class="text-sm font-medium text-muted">{{ organization.name }}</p>
            <h1 v-if="form.heading" class="mt-1 text-2xl font-semibold tracking-tight text-highlighted">
                {{ form.heading }}
            </h1>

            <div role="status" aria-live="polite">
                <div
                    v-if="submitted"
                    class="mt-6 flex flex-col items-center gap-3 rounded-lg border border-default bg-default px-6 py-10 text-center"
                >
                    <UIcon name="i-lucide-circle-check" class="size-8 text-success" />
                    <p class="text-sm whitespace-pre-line text-highlighted">{{ form.success_message }}</p>
                </div>
            </div>

            <UForm
                v-if="!submitted"
                :state="values"
                :validate="validate"
                :validate-on="[]"
                class="mt-6 flex flex-col gap-4 rounded-lg border border-default bg-default p-5 sm:p-6"
                @submit="submit"
                @error="onError"
            >
                <template v-for="field in form.fields" :key="field.key">
                    <UFormField v-if="field.type === 'checkbox'" :name="field.key">
                        <UCheckbox v-model="checks[field.key]" :label="field.label" :required="field.required" />
                    </UFormField>
                    <UFormField v-else :label="field.label" :name="field.key" :required="field.required">
                        <USelect
                            v-if="field.type === 'dropdown'"
                            v-model="values[field.key]"
                            :items="field.options"
                            :placeholder="field.placeholder"
                            class="w-full"
                        />
                        <UInput
                            v-else
                            v-model="values[field.key]"
                            :type="field.type"
                            :placeholder="field.placeholder"
                            :autocomplete="field.type === 'email' ? 'email' : 'off'"
                            :spellcheck="field.type === 'email' ? 'false' : undefined"
                            class="w-full"
                        />
                    </UFormField>
                </template>

                <div v-if="form.consents.length > 0" class="flex flex-col gap-2">
                    <UCheckbox
                        v-for="consent in form.consents"
                        :key="consent.subscription_type_id"
                        v-model="consents[consent.subscription_type_id]"
                        :label="consent.label"
                    />
                </div>

                <UButton type="submit" :label="form.submit_label" block :loading="submitting" class="mt-2" />
            </UForm>

            <footer class="mt-10 flex flex-col items-center gap-3 text-center text-xs text-muted">
                <a :href="organization.website" class="underline hover:text-highlighted">{{ organization.website }}</a>
                <span class="inline-flex items-center gap-1.5 opacity-80">
                    Powered by
                    <AppLogo :size="14" :wordmark="false" />
                    <span class="font-brand text-sm text-highlighted">Waystation</span>
                </span>
            </footer>
        </main>
    </div>
</template>
