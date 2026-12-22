<script setup lang="ts">
import type { FormError, TableColumn } from '@nuxt/ui';
import { Head, Link, router, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import { useConfirm } from '@/lib/confirm';
import { formatNumber, plural } from '@/lib/format';

type FieldType = 'text' | 'number' | 'date' | 'dropdown' | 'boolean';
type FieldObject = 'contact' | 'company';

interface Field {
    id: number;
    label: string;
    key: string;
    type: FieldType;
    options: string[];
    filled_count: number;
}

interface Tag {
    id: number;
    name: string;
    contact_count: number;
}

const props = defineProps<{ contactFields: Field[]; companyFields: Field[]; tags: Tag[] }>();

const confirm = useConfirm();
const toast = useToast();
const visit = { preserveScroll: true };

const types: Record<FieldType, { label: string; icon: string }> = {
    text: { label: 'Text', icon: 'i-lucide-type' },
    number: { label: 'Number', icon: 'i-lucide-hash' },
    date: { label: 'Date', icon: 'i-lucide-calendar' },
    dropdown: { label: 'Dropdown', icon: 'i-lucide-list' },
    boolean: { label: 'Yes or no', icon: 'i-lucide-square-check' },
};
const typeItems = Object.entries(types).map(([value, type]) => ({ value, label: type.label, icon: type.icon }));

const records: Record<FieldObject, { singular: string; plural: string }> = {
    contact: { singular: 'contact', plural: 'contacts' },
    company: { singular: 'company', plural: 'companies' },
};

const group = (object: FieldObject, title: string, fields: Field[]) => ({ object, title, fields });

const groups = computed(() => [
    group('contact', 'Contact fields', props.contactFields),
    group('company', 'Company fields', props.companyFields),
]);

const fieldColumns: TableColumn<Field>[] = [
    { accessorKey: 'label', header: 'Field' },
    { accessorKey: 'type', header: 'Type' },
    { accessorKey: 'key', header: 'Merge field' },
    { accessorKey: 'filled_count', header: 'Has a value' },
    { id: 'actions', header: '' },
];

const tagColumns: TableColumn<Tag>[] = [
    { accessorKey: 'name', header: 'Tag' },
    { accessorKey: 'contact_count', header: 'Contacts' },
    { id: 'actions', header: '' },
];

const mergeField = (object: FieldObject, key: string) => `{{${object}.${key}}}`;

const fieldOpen = ref(false);
const fieldObject = ref<FieldObject>('contact');
const editingField = ref<Field | null>(null);
const fieldForm = useForm({ label: '', type: 'text' as FieldType, options: [] as string[] });

const fieldKey = computed(() => {
    const key = editingField.value
        ? editingField.value.key
        : fieldForm.label
              .trim()
              .toLowerCase()
              .replace(/[^a-z0-9]+/g, '_')
              .replace(/^_|_$/g, '');
    return key ? mergeField(fieldObject.value, key) : '';
});
const typeLock = computed(() =>
    editingField.value && editingField.value.filled_count > 0
        ? `The type can't change once ${plural(editingField.value.filled_count, records[fieldObject.value].singular, records[fieldObject.value].plural)} have a value.`
        : '',
);

function openField(object: FieldObject, field: Field | null) {
    fieldObject.value = object;
    editingField.value = field;
    fieldForm.clearErrors();
    fieldForm.label = field ? field.label : '';
    fieldForm.type = field ? field.type : 'text';
    fieldForm.options = field ? [...field.options] : [];
    fieldOpen.value = true;
}

function validateField(): FormError[] {
    const errors: FormError[] = [];
    if (fieldForm.label.trim() === '') {
        errors.push({ name: 'label', message: 'Enter a name for the field.' });
    }
    if (fieldForm.type === 'dropdown' && fieldForm.options.length < 2) {
        errors.push({ name: 'options', message: 'Add at least two options.' });
    }
    return errors;
}

function saveField() {
    const options = { ...visit, onSuccess: () => (fieldOpen.value = false) };
    const field = editingField.value;

    if (field) {
        fieldForm.patch(`/settings/fields/${field.id}`, options);
    } else {
        fieldForm.transform((data) => ({ ...data, entity: fieldObject.value })).post('/settings/fields', options);
    }
}

async function deleteField(object: FieldObject, field: Field) {
    const approved = await confirm({
        title: `Delete ${field.label}?`,
        description: `Its value is removed from ${plural(field.filled_count, records[object].singular, records[object].plural)}. Emails that use ${mergeField(object, field.key)} leave it blank. This can't be undone.`,
        confirmLabel: 'Delete field',
    });
    if (approved) {
        router.delete(`/settings/fields/${field.id}`, {
            ...visit,
            onError: (errors) => toast.add({ title: errors.field, color: 'error' }),
        });
    }
}

const tagOpen = ref(false);
const editingTag = ref<Tag | null>(null);
const tagForm = useForm({ name: '' });

const tagUnchanged = computed(() => tagForm.name.trim() === editingTag.value?.name);
const mergeTarget = computed(() =>
    tagUnchanged.value
        ? undefined
        : props.tags.find(
              (tag) => tag.id !== editingTag.value?.id && tag.name.toLowerCase() === tagForm.name.trim().toLowerCase(),
          ),
);

function openTag(tag: Tag) {
    editingTag.value = tag;
    tagForm.clearErrors();
    tagForm.name = tag.name;
    tagOpen.value = true;
}

function validateTag(): FormError[] {
    return tagForm.name.trim() ? [] : [{ name: 'name', message: 'Enter a tag name.' }];
}

function saveTag() {
    const tag = editingTag.value;
    if (tag) {
        tagForm.patch(`/settings/tags/${tag.id}`, { ...visit, onSuccess: () => (tagOpen.value = false) });
    }
}

async function deleteTag(tag: Tag) {
    const approved = await confirm({
        title: `Delete the ${tag.name} tag?`,
        description: `It's removed from ${plural(tag.contact_count, 'contact')}. Segments that filter on it stop matching them.`,
        confirmLabel: 'Delete tag',
    });
    if (approved) {
        router.delete(`/settings/tags/${tag.id}`, visit);
    }
}
</script>

<template>
    <Head title="Fields and tags" />

    <SettingsLayout>
        <div>
            <SettingsSection v-for="g in groups" :key="g.object" :title="g.title" stacked>
                <template #actions>
                    <UButton
                        label="Add field"
                        icon="i-lucide-plus"
                        color="neutral"
                        variant="outline"
                        @click="openField(g.object, null)"
                    />
                </template>

                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="g.fields" :columns="fieldColumns">
                        <template #label-cell="{ row }">
                            <span class="font-medium text-highlighted">{{ row.original.label }}</span>
                            <p
                                v-if="row.original.type === 'dropdown'"
                                class="max-w-xs truncate text-xs text-muted"
                                v-text="row.original.options.join(', ')"
                            />
                        </template>
                        <template #type-cell="{ row }">
                            <span class="inline-flex items-center gap-1.5 text-muted">
                                <UIcon :name="types[row.original.type].icon" class="size-4" aria-hidden="true" />
                                <span v-text="types[row.original.type].label" />
                            </span>
                        </template>
                        <template #key-cell="{ row }">
                            <code
                                class="font-mono text-xs text-muted"
                                v-text="mergeField(g.object, row.original.key)"
                            />
                        </template>
                        <template #filled_count-cell="{ row }">
                            <span class="tabular-nums" v-text="formatNumber(row.original.filled_count)" />
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end gap-1">
                                <UButton
                                    label="Edit"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Edit ${row.original.label}`"
                                    @click="openField(g.object, row.original)"
                                />
                                <UButton
                                    icon="i-lucide-trash-2"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Delete ${row.original.label}`"
                                    @click="deleteField(g.object, row.original)"
                                />
                            </div>
                        </template>
                        <template #empty>
                            <div class="flex flex-col items-center gap-3 text-sm text-muted">
                                <p
                                    v-text="
                                        `No ${records[g.object].singular} fields yet. Add one to track details Waystation doesn't.`
                                    "
                                />
                                <UButton label="Add field" icon="i-lucide-plus" @click="openField(g.object, null)" />
                            </div>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>

            <SettingsSection title="Tags" stacked>
                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="tags" :columns="tagColumns">
                        <template #name-cell="{ row }">
                            <UBadge :label="row.original.name" color="neutral" variant="outline" size="sm" />
                        </template>
                        <template #contact_count-cell="{ row }">
                            <Link
                                v-if="row.original.contact_count"
                                :href="`/contacts?tags[]=${encodeURIComponent(row.original.name)}`"
                                class="text-primary tabular-nums hover:underline"
                                :aria-label="`${plural(row.original.contact_count, 'contact')} tagged ${row.original.name}`"
                                v-text="formatNumber(row.original.contact_count)"
                            />
                            <span v-else class="text-muted tabular-nums">0</span>
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end gap-1">
                                <UButton
                                    label="Rename"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Rename ${row.original.name}`"
                                    @click="openTag(row.original)"
                                />
                                <UButton
                                    icon="i-lucide-trash-2"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Delete ${row.original.name}`"
                                    @click="deleteTag(row.original)"
                                />
                            </div>
                        </template>
                        <template #empty>
                            <p class="text-sm text-muted">No tags yet. Add one from a contact page.</p>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="fieldOpen"
        :title="editingField ? `Edit ${editingField.label}` : `New ${records[fieldObject].singular} field`"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="field-form"
                :state="fieldForm"
                :validate="validateField"
                :validate-on="[]"
                class="flex flex-col gap-4"
                @submit="saveField"
            >
                <UFormField label="Name" name="label" required :error="fieldForm.errors.label">
                    <UInput v-model="fieldForm.label" placeholder="Industry" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Type" name="type" :help="typeLock || undefined" :error="fieldForm.errors.type">
                    <USelect v-model="fieldForm.type" :items="typeItems" :disabled="typeLock !== ''" class="w-full" />
                </UFormField>
                <UFormField
                    v-if="fieldForm.type === 'dropdown'"
                    label="Options"
                    name="options"
                    :error="fieldForm.errors.options"
                >
                    <UInputTags v-model="fieldForm.options" placeholder="Add an option…" class="w-full" />
                </UFormField>
                <div v-if="fieldKey" class="text-sm">
                    <div class="mb-1 font-medium text-default">Merge field</div>
                    <code class="font-mono text-xs text-muted" v-text="fieldKey" />
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="fieldOpen = false" />
            <UButton
                type="submit"
                form="field-form"
                :label="editingField ? 'Save field' : 'Add field'"
                :loading="fieldForm.processing"
            />
        </template>
    </UModal>

    <UModal v-model:open="tagOpen" :title="`Rename ${editingTag?.name}`" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="tag-form"
                :state="tagForm"
                :validate="validateTag"
                :validate-on="[]"
                class="flex flex-col gap-4"
                @submit="saveTag"
            >
                <UFormField label="Name" name="name" required :error="tagForm.errors.name">
                    <UInput v-model="tagForm.name" autocomplete="off" class="w-full" />
                </UFormField>
                <UAlert
                    v-if="mergeTarget && editingTag"
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-merge"
                    :title="`${mergeTarget.name} already exists`"
                    :description="`Saving merges ${editingTag.name} into it. ${plural(editingTag.contact_count, 'contact')} get the ${mergeTarget.name} tag. This can't be undone.`"
                />
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="tagOpen = false" />
            <UButton
                type="submit"
                form="tag-form"
                :label="mergeTarget ? 'Merge tags' : 'Save tag'"
                :color="mergeTarget ? 'warning' : 'primary'"
                :disabled="tagUnchanged"
                :loading="tagForm.processing"
            />
        </template>
    </UModal>
</template>
