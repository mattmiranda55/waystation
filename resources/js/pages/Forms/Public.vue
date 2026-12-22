<script setup lang="ts">
import type { FormError, FormErrorEvent } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import BrandLogo from '@/components/BrandLogo.vue';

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
    organization: { name: string };
    embedded: boolean;
    page: string;
    form: {
        id: number;
        closed: boolean;
        heading: string;
        fields: PublicField[];
        consents: { subscription_type_id: number; label: string }[];
        submit_label: string;
        after_submit: 'message' | 'redirect';
        success_message: string;
        redirect_url: string;
    };
}>();

const inputFields = props.form.fields.filter((field) => field.type !== 'checkbox');
const values = ref(Object.fromEntries(inputFields.map((field) => [field.key, ''])));
const checkboxFields = props.form.fields.filter((field) => field.type === 'checkbox');
const checks = ref(Object.fromEntries(checkboxFields.map((field) => [field.key, false])));
const consents = ref(Object.fromEntries(props.form.consents.map((consent) => [consent.subscription_type_id, false])));

const entry = useTemplateRef('entry');
const root = useTemplateRef('root');
const submitting = ref(false);
const submitted = ref(false);
const closed = ref(props.form.closed);
const failure = ref('');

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

// Inside an iframe the visitor is on the page that embeds the form, which the embed script passes along.
function pageUrl() {
    if (!props.embedded) {
        return window.location.href;
    }

    return props.page === '' ? document.referrer : props.page;
}

async function submit() {
    submitting.value = true;
    failure.value = '';
    const request = fetch(`/f/${props.form.id}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({
            values: { ...values.value, ...checks.value },
            consents: Object.entries(consents.value)
                .filter(([, checked]) => checked)
                .map(([id]) => Number(id)),
            page_url: pageUrl(),
            referrer: props.embedded ? '' : document.referrer,
        }),
    });
    let response: Response;
    try {
        response = await request;
    } catch {
        failure.value = "We couldn't reach the server. Check your connection and try again.";
        return;
    } finally {
        submitting.value = false;
    }

    if (response.status === 422) {
        const body: { errors: Record<string, string[]> } = await response.json();
        entry.value?.setErrors(Object.entries(body.errors).map(([name, messages]) => ({ name, message: messages[0] })));
        return;
    }
    if (response.status === 410) {
        closed.value = true;
        return;
    }
    if (response.status === 429) {
        failure.value = 'Too many submissions from your network. Wait a minute and try again.';
        return;
    }
    if (!response.ok) {
        failure.value = "We couldn't save your details. Try again in a minute.";
        return;
    }

    if (props.form.after_submit === 'redirect') {
        window.open(props.form.redirect_url, '_top');
        return;
    }
    submitted.value = true;
}

let observer: ResizeObserver | undefined;

onMounted(() => {
    if (!props.embedded) {
        return;
    }
    observer = new ResizeObserver(([entry]) => {
        window.parent.postMessage(
            { type: 'waystation:height', height: Math.ceil(entry.borderBoxSize[0].blockSize) },
            '*',
        );
    });
    observer.observe(root.value!);
});

onBeforeUnmount(() => observer?.disconnect());
</script>

<template>
    <Head :title="form.heading ? `${form.heading} | ${organization.name}` : organization.name" />

    <div
        ref="root"
        class="flex flex-col items-center"
        :class="embedded ? 'p-1' : 'min-h-screen bg-canvas px-4 py-12 sm:py-20'"
    >
        <main class="w-full max-w-lg">
            <BrandLogo v-if="!embedded" :size="28" :class="$page.props.brand.logo_url && 'mb-3'">
                <p class="text-sm font-medium text-muted">{{ organization.name }}</p>
            </BrandLogo>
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
                <div
                    v-else-if="closed"
                    class="mt-6 rounded-lg border border-default bg-default px-6 py-10 text-center text-sm text-highlighted"
                >
                    This form is closed and isn't taking submissions.
                </div>
            </div>

            <UForm
                v-if="!submitted && !closed"
                ref="entry"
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

                <UAlert v-if="failure" color="error" variant="subtle" :description="failure" />

                <UButton type="submit" :label="form.submit_label" block :loading="submitting" class="mt-2" />
            </UForm>

            <footer
                class="flex flex-col items-center gap-3 text-center text-xs text-muted"
                :class="embedded ? 'mt-4' : 'mt-10'"
            >
                <span class="inline-flex items-center gap-1.5 opacity-80">
                    Powered by
                    <AppLogo :size="14" :wordmark="false" />
                    <span class="font-brand text-sm text-highlighted">Waystation</span>
                </span>
            </footer>
        </main>
    </div>
</template>
