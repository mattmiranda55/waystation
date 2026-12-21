<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import BrandLogo from '@/components/BrandLogo.vue';

interface PreferenceType {
    id: number;
    name: string;
    description: string | null;
    subscribed: boolean;
}

const props = defineProps<{
    token: string | null;
    organization: { name: string };
    contact: { email: string };
    subscriptionTypes: PreferenceType[];
    unsubscribedFromAll: boolean;
}>();

const initial = Object.fromEntries(props.subscriptionTypes.map((type) => [type.id, type.subscribed]));
const choices = ref({ ...initial });
const savedChoices = ref({ ...initial });
const unsubscribedAll = ref(props.unsubscribedFromAll);
const confirmOpen = ref(false);
const saved = ref(false);
const saveError = ref('');

const dirty = computed(() =>
    props.subscriptionTypes.some((type) => choices.value[type.id] !== savedChoices.value[type.id]),
);

// The preview has no token, so its changes stay on the page.
function save() {
    saveError.value = '';
    const submitted = { ...choices.value };
    const changes = Object.entries(submitted).filter(([id, value]) => value !== savedChoices.value[Number(id)]);
    const done = () => {
        savedChoices.value = submitted;
        saved.value = true;
    };
    if (!props.token) {
        done();
        return;
    }

    router.patch(
        `/preferences/${props.token}`,
        { subscriptions: Object.fromEntries(changes) },
        {
            preserveScroll: true,
            onSuccess: done,
            onError: (errors) => (saveError.value = errors.subscriptions),
        },
    );
}

function unsubscribeAll() {
    const done = () => {
        unsubscribedAll.value = true;
        confirmOpen.value = false;
    };
    if (!props.token) {
        done();
        return;
    }

    router.post(`/preferences/${props.token}/suppression`, undefined, { preserveScroll: true, onSuccess: done });
}

function resubscribe() {
    const done = () => {
        unsubscribedAll.value = false;
        saved.value = false;
    };
    if (!props.token) {
        done();
        return;
    }

    router.delete(`/preferences/${props.token}/suppression`, { preserveScroll: true, onSuccess: done });
}
</script>

<template>
    <Head :title="`Email preferences for ${organization.name}`" />

    <div class="flex min-h-screen flex-col items-center bg-canvas px-4 py-12 sm:py-20">
        <main class="w-full max-w-xl">
            <BrandLogo :size="28" :class="$page.props.brand.logo_url && 'mb-3'">
                <p class="text-sm font-medium text-muted">{{ organization.name }}</p>
            </BrandLogo>
            <h1 class="mt-1 text-2xl font-semibold tracking-tight text-highlighted">Email preferences</h1>
            <p class="mt-2 text-sm text-muted">
                Choose which emails {{ organization.name }} sends to
                <span class="font-medium text-highlighted">{{ contact.email }}</span>.
            </p>

            <div role="status" aria-live="polite">
                <UAlert
                    v-if="unsubscribedAll"
                    class="mt-6"
                    icon="i-lucide-mail-x"
                    color="neutral"
                    variant="subtle"
                    title="You are unsubscribed from all email"
                    :description="`${organization.name} will not send marketing or sales email to this address. Messages you ask for, like password resets, still arrive.`"
                    :actions="[
                        { label: 'Subscribe again', color: 'neutral', variant: 'outline', onClick: resubscribe },
                    ]"
                />
                <UAlert v-else-if="saveError" class="mt-6" color="error" variant="subtle" :title="saveError" />
                <UAlert
                    v-else-if="saved && !dirty"
                    class="mt-6"
                    icon="i-lucide-circle-check"
                    color="success"
                    variant="subtle"
                    title="Preferences saved"
                    :description="`Changes apply to the next email from ${organization.name}. One that is already on its way may still arrive.`"
                />
            </div>

            <template v-if="!unsubscribedAll">
                <form
                    v-if="subscriptionTypes.length"
                    class="mt-6 rounded-lg border border-default bg-default"
                    @submit.prevent="save"
                >
                    <fieldset>
                        <legend class="sr-only">Email types</legend>
                        <ul class="divide-y divide-default">
                            <li
                                v-for="type in subscriptionTypes"
                                :key="type.id"
                                class="flex items-start gap-4 px-5 py-4"
                            >
                                <div class="min-w-0 flex-1">
                                    <label :for="`type-${type.id}`" class="text-sm font-medium text-highlighted">
                                        {{ type.name }}
                                    </label>
                                    <p :id="`type-${type.id}-description`" class="mt-0.5 text-sm text-muted">
                                        {{ type.description }}
                                    </p>
                                </div>
                                <USwitch
                                    :id="`type-${type.id}`"
                                    v-model="choices[type.id]"
                                    :aria-describedby="`type-${type.id}-description`"
                                    class="mt-0.5"
                                    @update:model-value="saved = false"
                                />
                            </li>
                        </ul>
                    </fieldset>
                    <div class="flex items-center justify-end gap-3 border-t border-default px-5 py-3">
                        <span v-if="dirty" class="me-auto text-xs text-muted">You have unsaved changes.</span>
                        <UButton type="submit" label="Save preferences" :disabled="!dirty" />
                    </div>
                </form>

                <div class="mt-6 rounded-lg border border-default bg-default px-5 py-4">
                    <h2 class="text-sm font-medium text-highlighted">Unsubscribe from all</h2>
                    <p class="mt-0.5 text-sm text-muted">
                        Stop every marketing and sales email from {{ organization.name }}, including types added later.
                    </p>
                    <UButton
                        label="Unsubscribe from all"
                        color="error"
                        variant="outline"
                        class="mt-3"
                        @click="confirmOpen = true"
                    />
                </div>
            </template>

            <footer class="mt-10 flex flex-col items-center gap-3 text-center text-xs text-muted">
                <p>{{ organization.name }}</p>
                <span class="inline-flex items-center gap-1.5 opacity-80">
                    Sent with
                    <AppLogo :size="14" :wordmark="false" />
                    <span class="font-brand text-sm text-highlighted">Waystation</span>
                </span>
            </footer>
        </main>
    </div>

    <UModal v-model:open="confirmOpen" title="Unsubscribe from all email" :ui="{ footer: 'justify-end' }">
        <template #body>
            <p class="text-sm">
                {{ contact.email }} will stop getting every marketing and sales email from {{ organization.name }}. You
                can subscribe again from this page.
            </p>
        </template>
        <template #footer>
            <UButton label="Keep my subscriptions" color="neutral" variant="ghost" @click="confirmOpen = false" />
            <UButton label="Unsubscribe from all" color="error" @click="unsubscribeAll" />
        </template>
    </UModal>
</template>
