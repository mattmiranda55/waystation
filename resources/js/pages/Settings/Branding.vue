<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { useColorMode } from '@vueuse/core';
import { computed, ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { brandVariables, isHex } from '@/lib/brand';

const props = defineProps<{
    organization: string;
    brand: { color: string | null; logo_url: string | null; logo_dark_url: string | null };
}>();

const { state } = useColorMode();
const dark = computed(() => state.value === 'dark');

const presets = [
    { label: 'Waystation green', value: null, swatch: '#267354' },
    { label: 'Blue', value: '#2563eb', swatch: '#2563eb' },
    { label: 'Indigo', value: '#4f46e5', swatch: '#4f46e5' },
    { label: 'Violet', value: '#7c3aed', swatch: '#7c3aed' },
    { label: 'Rose', value: '#e11d48', swatch: '#e11d48' },
    { label: 'Orange', value: '#ea580c', swatch: '#ea580c' },
    { label: 'Teal', value: '#0d9488', swatch: '#0d9488' },
    { label: 'Slate', value: '#475569', swatch: '#475569' },
];

const color = ref(props.brand.color);
const customFor = (value: string | null) => (value && !presets.some((preset) => preset.value === value) ? value : '');
const customHex = ref(customFor(props.brand.color));
const logo = ref<File | null>(null);
const logoDark = ref<File | null>(null);
const removeLogo = ref(false);
const removeLogoDark = ref(false);
const saving = ref(false);
const errors = ref<Record<string, string>>({});

const dirty = computed(
    () =>
        color.value !== props.brand.color ||
        logo.value !== null ||
        logoDark.value !== null ||
        removeLogo.value ||
        removeLogoDark.value,
);
const customError = computed(() =>
    customHex.value && !isHex(customHex.value) ? 'Enter a hex color like #1f5c45.' : undefined,
);

const storedLogo = computed(() => (removeLogo.value ? null : props.brand.logo_url));
const storedLogoDark = computed(() => (removeLogoDark.value ? null : props.brand.logo_dark_url));
const logoUrl = computed(() => (logo.value ? URL.createObjectURL(logo.value) : storedLogo.value));
const logoDarkUrl = computed(() => (logoDark.value ? URL.createObjectURL(logoDark.value) : storedLogoDark.value));
const previewLogo = computed(() => (dark.value && logoDarkUrl.value ? logoDarkUrl.value : logoUrl.value));

const previewStyle = computed(() => (color.value ? brandVariables(color.value, dark.value) : {}));

function pickPreset(value: string | null) {
    color.value = value;
    customHex.value = '';
}

function useCustom(value: string) {
    customHex.value = value;
    if (isHex(value)) {
        color.value = value.toLowerCase();
    }
}

function discard() {
    color.value = props.brand.color;
    customHex.value = customFor(props.brand.color);
    logo.value = null;
    logoDark.value = null;
    removeLogo.value = false;
    removeLogoDark.value = false;
    errors.value = {};
}

function save() {
    router.put(
        '/settings/branding',
        {
            color: color.value || '',
            logo: logo.value,
            logo_dark: logoDark.value,
            remove_logo: removeLogo.value ? '1' : '0',
            remove_logo_dark: removeLogoDark.value ? '1' : '0',
        },
        {
            forceFormData: true,
            preserveScroll: true,
            onStart: () => (saving.value = true),
            onError: (fieldErrors) => (errors.value = fieldErrors),
            onSuccess: () => discard(),
            onFinish: () => (saving.value = false),
        },
    );
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head title="Branding" />

    <SettingsLayout>
        <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-[minmax(0,1fr)_400px]">
            <div>
                <SettingsSection title="Brand color">
                    <div class="flex flex-col gap-4">
                        <div class="flex flex-wrap gap-2" role="radiogroup" aria-label="Brand color">
                            <UTooltip v-for="preset in presets" :key="preset.label" :text="preset.label">
                                <button
                                    type="button"
                                    role="radio"
                                    :aria-checked="color === preset.value"
                                    :aria-label="preset.label"
                                    class="grid size-9 place-items-center rounded-full ring-offset-2 ring-offset-(--ui-bg) transition focus-visible:ring-2 focus-visible:ring-(--ui-border-accented) focus-visible:outline-none"
                                    :class="color === preset.value && 'ring-2 ring-(--ui-text-highlighted)'"
                                    :style="{ backgroundColor: preset.swatch }"
                                    @click="pickPreset(preset.value)"
                                >
                                    <UIcon
                                        v-if="color === preset.value"
                                        name="i-lucide-check"
                                        class="size-4 text-white"
                                    />
                                </button>
                            </UTooltip>
                        </div>
                        <UFormField label="Custom color" :error="customError || errors.color" class="max-w-56">
                            <UInput
                                :model-value="customHex"
                                placeholder="#1f5c45"
                                autocomplete="off"
                                spellcheck="false"
                                class="w-full"
                                :ui="{ base: 'font-mono' }"
                                @update:model-value="(value) => useCustom(String(value))"
                            >
                                <template #leading>
                                    <input
                                        type="color"
                                        :value="color || '#267354'"
                                        aria-label="Pick a custom color"
                                        class="size-5 cursor-pointer rounded border-0 bg-transparent p-0"
                                        @input="useCustom(($event.target as HTMLInputElement).value)"
                                    />
                                </template>
                            </UInput>
                        </UFormField>
                    </div>
                </SettingsSection>

                <SettingsSection title="Logo">
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <UFormField label="Logo" :error="errors.logo">
                            <div
                                v-if="storedLogo && !logo"
                                class="flex min-h-28 flex-col items-start justify-between gap-3 rounded-md border border-default p-3"
                            >
                                <img :src="storedLogo" :alt="organization" class="max-h-10 max-w-full" />
                                <UButton
                                    label="Remove logo"
                                    color="neutral"
                                    variant="outline"
                                    size="xs"
                                    @click="removeLogo = true"
                                />
                            </div>
                            <UFileUpload
                                v-else
                                v-model="logo"
                                accept="image/png"
                                label="Drop a PNG logo here"
                                class="min-h-28 w-full"
                            />
                        </UFormField>
                        <UFormField label="Logo for dark mode" hint="Optional" :error="errors.logo_dark">
                            <div
                                v-if="storedLogoDark && !logoDark"
                                class="flex min-h-28 flex-col items-start justify-between gap-3 rounded-md border border-default bg-neutral-900 p-3"
                            >
                                <img :src="storedLogoDark" :alt="organization" class="max-h-10 max-w-full" />
                                <UButton
                                    label="Remove logo"
                                    color="neutral"
                                    variant="outline"
                                    size="xs"
                                    @click="removeLogoDark = true"
                                />
                            </div>
                            <UFileUpload
                                v-else
                                v-model="logoDark"
                                accept="image/png"
                                label="Drop a PNG logo here"
                                class="min-h-28 w-full"
                            />
                        </UFormField>
                    </div>
                </SettingsSection>

                <div
                    v-if="dirty"
                    class="sticky bottom-0 z-10 -mx-1 mt-2 flex items-center justify-between gap-3 rounded-md border border-default bg-default/95 px-4 py-3 shadow-sm backdrop-blur"
                    role="region"
                    aria-label="Unsaved changes"
                >
                    <span class="text-sm text-muted">You have unsaved changes.</span>
                    <div class="flex items-center gap-2">
                        <UButton label="Discard changes" color="neutral" variant="ghost" @click="discard" />
                        <UButton label="Save branding" :loading="saving" @click="save" />
                    </div>
                </div>
            </div>

            <aside class="flex flex-col gap-4 xl:sticky xl:top-4" :style="previewStyle" aria-label="Preview">
                <h2 class="text-sm font-semibold text-highlighted">Preview</h2>

                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <div class="flex">
                        <div
                            class="flex w-32 shrink-0 flex-col gap-1 border-r border-default bg-elevated/40 p-2 text-xs"
                        >
                            <div class="mb-2 flex h-7 items-center px-1.5">
                                <img
                                    v-if="previewLogo"
                                    :src="previewLogo"
                                    :alt="organization"
                                    class="max-h-6 max-w-full"
                                />
                                <AppLogo v-else :size="18" />
                            </div>
                            <span class="rounded bg-primary/10 px-2 py-1.5 font-medium text-primary">Contacts</span>
                            <span class="px-2 py-1.5 text-muted">Companies</span>
                            <span class="px-2 py-1.5 text-muted">Leads</span>
                        </div>
                        <div class="flex min-w-0 flex-1 flex-col gap-3 p-3">
                            <div class="flex items-center justify-between gap-2">
                                <span class="text-sm font-semibold text-highlighted">Contacts</span>
                                <UButton label="New contact" icon="i-lucide-plus" size="xs" />
                            </div>
                            <div class="flex items-center gap-2 text-xs">
                                <UBadge label="Lead" variant="subtle" size="sm" />
                                <span class="text-primary underline">Grace Kim</span>
                            </div>
                            <USwitch :model-value="true" label="Track opens" size="sm" />
                        </div>
                    </div>
                </div>

                <div class="rounded-md border border-default bg-canvas p-4">
                    <img v-if="previewLogo" :src="previewLogo" :alt="organization" class="mb-3 max-h-6" />
                    <p v-else class="mb-3 text-xs font-medium text-muted">{{ organization }}</p>
                    <p class="text-sm font-semibold text-highlighted">Request a demo</p>
                    <UInput placeholder="Work email" size="sm" class="mt-2 w-full" disabled />
                    <UButton label="Request demo" size="sm" block class="mt-2" />
                </div>

                <div class="rounded-md border border-default bg-white p-4 text-[#1a1d1c]">
                    <img v-if="logoUrl" :src="logoUrl" :alt="organization" class="mb-3 max-h-6" />
                    <p v-else class="mb-3 text-xs font-semibold">{{ organization }}</p>
                    <p class="text-sm font-semibold">You're invited to {{ organization }}</p>
                    <span
                        class="mt-3 inline-block rounded px-3 py-1.5 text-xs font-medium text-white"
                        :style="{ backgroundColor: color || '#09090b' }"
                    >
                        Accept invite
                    </span>
                </div>
            </aside>
        </div>
    </SettingsLayout>
</template>
