<script setup lang="ts">
import type { DropdownMenuItem, SelectItem } from '@nuxt/ui';
import { Head, router, usePage } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

import DashboardWidget, {
    type Metric,
    type Visualization,
    type Widget,
    type WidgetSize,
} from '@/components/DashboardWidget.vue';
import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { formatDate } from '@/lib/format';
import { useIsAdmin } from '@/lib/roles';

type Range = '30d' | '90d' | '12m';
type Sharing = 'private' | 'team' | 'everyone';

const props = defineProps<{
    dashboard: {
        id: number;
        name: string;
        owner: { id: number; name: string };
        sharing: Sharing;
        team: { id: number; name: string } | null;
        updated_at: string;
        can_edit: boolean;
        can_share: boolean;
    };
    filters: { range: Range };
    teams: { id: number; name: string }[];
    widgets: Widget[];
    metrics: Metric[];
    embedUrl: string;
}>();

const page = usePage();

const metricsByKey = computed<Record<string, Metric>>(() =>
    Object.fromEntries(props.metrics.map((metric) => [metric.key, metric])),
);

const rangeItems = [
    { value: '30d', label: 'Last 30 days' },
    { value: '90d', label: 'Last 90 days' },
    { value: '12m', label: 'Last 12 months' },
];

const range = ref(props.filters.range);
watch(range, (value) => {
    router.get(
        `/dashboards/${props.dashboard.id}`,
        { range: value },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});

const sharingLabel = computed(() => {
    if (props.dashboard.sharing === 'everyone') {
        return 'Shared with everyone';
    }
    if (props.dashboard.sharing === 'team' && props.dashboard.team) {
        return `Shared with ${props.dashboard.team.name}`;
    }

    return null;
});

const widgets = ref(props.widgets.map((widget) => ({ ...widget })));
watch(
    () => props.widgets,
    (saved) => {
        widgets.value = saved.map((widget) => ({ ...widget }));
    },
);
const editing = ref(false);
const saving = ref(false);
let snapshot: Widget[] = [];
const dirty = computed(() => editing.value && JSON.stringify(widgets.value) !== JSON.stringify(props.widgets));

function startEditing() {
    snapshot = widgets.value.map((widget) => ({ ...widget }));
    editing.value = true;
}

function cancelEditing() {
    widgets.value = snapshot;
    editing.value = false;
}

function saveLayout() {
    router.put(
        `/dashboards/${props.dashboard.id}/layout`,
        {
            widgets: widgets.value.map((widget) => ({
                id: widget.id,
                metric: widget.metric,
                visualization: widget.visualization,
                size: widget.size,
            })),
        },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (saving.value = true),
            onSuccess: () => (editing.value = false),
            onFinish: () => (saving.value = false),
        },
    );
}

function move(index: number, offset: number) {
    const list = [...widgets.value];
    const [widget] = list.splice(index, 1);
    list.splice(index + offset, 0, widget);
    widgets.value = list;
}

function resize(widget: Widget) {
    widget.size = widget.size === 'wide' ? 'small' : 'wide';
}

function remove(index: number) {
    widgets.value.splice(index, 1);
}

function duplicate() {
    router.post(`/dashboards/${props.dashboard.id}/copies`);
}

function widgetMenu(widget: Widget): DropdownMenuItem[] {
    return [
        { label: 'Embed widget', icon: 'i-lucide-code', onSelect: () => openEmbed(widget) },
        { label: 'Open in Analytics', icon: 'i-lucide-chart-line', to: '/analytics' },
    ];
}

const embedOpen = ref(false);
const embedWidget = ref<Widget | null>(null);

function openEmbed(widget: Widget | null) {
    embedWidget.value = widget;
    embedOpen.value = true;
}

const embedSnippet = computed(() => {
    const widget = embedWidget.value;
    const src = widget
        ? `${props.embedUrl}/widgets/${widget.id}?token=EMBED_TOKEN`
        : `${props.embedUrl}?token=EMBED_TOKEN`;
    const title = widget ? metricsByKey.value[widget.metric].label : props.dashboard.name;
    const height = widget ? 360 : 800;

    return `<iframe src="${src}" title="${title}" width="100%" height="${height}" style="border: 0"></iframe>`;
});

const visualizationLabels: Record<Visualization, string> = {
    stat: 'Number',
    line: 'Line chart',
    area: 'Area chart',
    bar: 'Bar chart',
    table: 'Table',
};

function visualizationsFor(metric: Metric) {
    const list: Visualization[] = [];
    if (metric.stat) {
        list.push('stat');
    }
    if (metric.chart) {
        list.push('line', 'area', 'bar');
    }
    if (metric.table) {
        list.push('table');
    }

    return list;
}

const areas = [...new Set(props.metrics.map((metric) => metric.area))];
const metricItems: SelectItem[][] = areas.map((area) => [
    { type: 'label' as const, label: area },
    ...props.metrics
        .filter((metric) => metric.area === area)
        .map((metric) => ({ label: metric.label, value: metric.key })),
]);

const addOpen = ref(false);
const draft = ref<{ metric: string; visualization: Visualization; size: WidgetSize }>({
    metric: props.metrics[0].key,
    visualization: 'stat',
    size: 'small',
});
const draftMetric = computed(() => metricsByKey.value[draft.value.metric]);
const visualizationItems = computed(() =>
    visualizationsFor(draftMetric.value).map((value) => ({ value, label: visualizationLabels[value] })),
);
const sizeItems = [
    { value: 'small', label: 'Small' },
    { value: 'wide', label: 'Wide' },
];

watch(
    () => draft.value.metric,
    () => {
        const visualization = visualizationsFor(draftMetric.value)[0];
        draft.value.visualization = visualization;
        draft.value.size = visualization === 'stat' ? 'small' : 'wide';
    },
);

watch(
    () => draft.value.visualization,
    (visualization) => {
        draft.value.size = visualization === 'stat' ? 'small' : 'wide';
    },
);

function openAdd() {
    if (!editing.value) {
        startEditing();
    }
    addOpen.value = true;
}

function addWidget() {
    const id = Math.max(0, ...widgets.value.map((widget) => widget.id)) + 1;
    widgets.value.push({ id, ...draft.value });
    addOpen.value = false;
}

const isAdmin = useIsAdmin();

const shareOpen = ref(false);
const shareChoice = ref<Sharing>(props.dashboard.sharing);
const shareTeam = ref(props.dashboard.team ? String(props.dashboard.team.id) : '');

const shareItems = computed(() => [
    { value: 'private', label: 'Only me' },
    { value: 'team', label: 'A team' },
    ...(isAdmin.value ? [{ value: 'everyone', label: 'Everyone' }] : []),
]);
const teamItems = computed(() => props.teams.map((team) => ({ value: String(team.id), label: team.name })));

function openShare() {
    shareChoice.value = props.dashboard.sharing;
    shareTeam.value = props.dashboard.team ? String(props.dashboard.team.id) : '';
    shareOpen.value = true;
}

const sharingSaving = ref(false);

function saveSharing() {
    router.put(
        `/dashboards/${props.dashboard.id}/sharing`,
        { sharing: shareChoice.value, team_id: shareChoice.value === 'team' ? Number(shareTeam.value) : null },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (sharingSaving.value = true),
            onSuccess: () => (shareOpen.value = false),
            onFinish: () => (sharingSaving.value = false),
        },
    );
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="dashboard.name" />

    <PageHeader :title="dashboard.name" :back="{ href: '/dashboards', label: 'Dashboards' }">
        <template #badges>
            <StatusBadge v-if="sharingLabel" tone="info">{{ sharingLabel }}</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Owned by {{ dashboard.owner.name }}. Updated
                <time :datetime="dashboard.updated_at">{{ formatDate(dashboard.updated_at) }}</time>.
            </p>
        </template>
        <template #actions>
            <template v-if="editing">
                <UButton label="Add widget" icon="i-lucide-plus" color="neutral" variant="outline" @click="openAdd" />
                <UButton label="Cancel" color="neutral" variant="ghost" @click="cancelEditing" />
                <UButton label="Save layout" icon="i-lucide-check" :loading="saving" @click="saveLayout" />
            </template>
            <template v-else>
                <USelect
                    v-model="range"
                    :items="rangeItems"
                    value-key="value"
                    icon="i-lucide-calendar"
                    aria-label="Date range"
                    class="w-44"
                />
                <UButton
                    v-if="dashboard.can_edit"
                    label="Edit layout"
                    icon="i-lucide-layout-grid"
                    color="neutral"
                    variant="outline"
                    @click="startEditing"
                />
                <UButton
                    v-if="dashboard.can_share"
                    label="Share"
                    icon="i-lucide-users"
                    color="neutral"
                    variant="outline"
                    @click="openShare"
                />
                <UButton
                    label="Embed"
                    icon="i-lucide-code"
                    color="neutral"
                    variant="outline"
                    @click="openEmbed(null)"
                />
                <UButton label="Duplicate" icon="i-lucide-copy" color="neutral" variant="outline" @click="duplicate" />
            </template>
        </template>
    </PageHeader>

    <div
        v-if="!widgets.length && !editing"
        class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-4 py-10 text-center"
    >
        <p class="text-sm text-muted">This dashboard has no widgets. Add one to start tracking a metric.</p>
        <UButton v-if="dashboard.can_edit" label="Add widget" icon="i-lucide-plus" size="sm" @click="openAdd" />
    </div>

    <section v-else class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4" aria-label="Widgets">
        <div
            v-for="(widget, index) in widgets"
            :key="widget.id"
            class="min-w-0"
            :class="[
                widget.size === 'wide' && 'md:col-span-2',
                editing && 'rounded-md outline-1 outline-offset-2 outline-primary/40 outline-dashed',
            ]"
        >
            <DashboardWidget :metric="metricsByKey[widget.metric]" :visualization="widget.visualization">
                <template #actions>
                    <template v-if="editing">
                        <UTooltip text="Move earlier">
                            <UButton
                                icon="i-lucide-arrow-left"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                :disabled="index === 0"
                                :aria-label="`Move ${metricsByKey[widget.metric].label} earlier`"
                                :ui="{ leadingIcon: 'rotate-90 md:rotate-0' }"
                                @click="move(index, -1)"
                            />
                        </UTooltip>
                        <UTooltip text="Move later">
                            <UButton
                                icon="i-lucide-arrow-right"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                :disabled="index === widgets.length - 1"
                                :aria-label="`Move ${metricsByKey[widget.metric].label} later`"
                                :ui="{ leadingIcon: 'rotate-90 md:rotate-0' }"
                                @click="move(index, 1)"
                            />
                        </UTooltip>
                        <UTooltip :text="widget.size === 'wide' ? 'Make small' : 'Make wide'">
                            <UButton
                                :icon="widget.size === 'wide' ? 'i-lucide-minimize-2' : 'i-lucide-maximize-2'"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                :aria-label="`${widget.size === 'wide' ? 'Make small' : 'Make wide'}: ${metricsByKey[widget.metric].label}`"
                                @click="resize(widget)"
                            />
                        </UTooltip>
                        <UTooltip text="Remove">
                            <UButton
                                icon="i-lucide-x"
                                color="error"
                                variant="ghost"
                                size="xs"
                                :aria-label="`Remove ${metricsByKey[widget.metric].label}`"
                                @click="remove(index)"
                            />
                        </UTooltip>
                    </template>
                    <UDropdownMenu v-else :items="widgetMenu(widget)" :content="{ align: 'end' }">
                        <UButton
                            icon="i-lucide-ellipsis"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            :aria-label="`Actions for ${metricsByKey[widget.metric].label}`"
                        />
                    </UDropdownMenu>
                </template>
            </DashboardWidget>
        </div>

        <button
            v-if="editing"
            type="button"
            class="flex min-h-32 items-center justify-center gap-2 rounded-md border border-dashed border-accented text-sm text-muted hover:border-primary hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary"
            @click="openAdd"
        >
            <UIcon name="i-lucide-plus" class="size-4" />
            Add widget
        </button>
    </section>

    <UModal v-model:open="addOpen" title="Add widget" :ui="{ footer: 'justify-end', content: 'sm:max-w-xl' }">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Metric" name="metric">
                    <USelect v-model="draft.metric" :items="metricItems" value-key="value" class="w-full" />
                </UFormField>
                <URadioGroup
                    v-model="draft.visualization"
                    legend="Show as"
                    :items="visualizationItems"
                    variant="card"
                    :ui="{ fieldset: 'grid grid-cols-2 gap-2 sm:grid-cols-3' }"
                />
                <URadioGroup
                    v-model="draft.size"
                    legend="Size"
                    :items="sizeItems"
                    variant="card"
                    orientation="horizontal"
                    :ui="{ fieldset: 'grid grid-cols-2 gap-2' }"
                />
                <div>
                    <p class="mb-2 text-sm font-medium text-default">Preview</p>
                    <DashboardWidget :metric="draftMetric" :visualization="draft.visualization" compact />
                </div>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="addOpen = false" />
            <UButton label="Add widget" @click="addWidget" />
        </template>
    </UModal>

    <UModal v-model:open="shareOpen" title="Share dashboard" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-5">
                <URadioGroup v-model="shareChoice" legend="Who can see it" :items="shareItems" variant="card" />
                <UFormField v-if="shareChoice === 'team'" label="Team" name="team" required>
                    <USelect
                        v-model="shareTeam"
                        :items="teamItems"
                        value-key="value"
                        placeholder="Choose a team"
                        class="w-full"
                    />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="shareOpen = false" />
            <UButton
                label="Save sharing"
                :disabled="shareChoice === 'team' && !shareTeam"
                :loading="sharingSaving"
                @click="saveSharing"
            />
        </template>
    </UModal>

    <UModal
        v-model:open="embedOpen"
        :title="embedWidget ? `Embed ${metricsByKey[embedWidget.metric].label}` : 'Embed dashboard'"
        :ui="{ footer: 'justify-between', content: 'sm:max-w-xl' }"
    >
        <template #body>
            <div class="flex flex-col gap-2">
                <div class="flex items-center justify-between">
                    <span class="text-sm font-medium text-default">Embed code</span>
                    <CopyTextButton :value="embedSnippet" label="Copy embed code" />
                </div>
                <pre
                    class="overflow-x-auto rounded-md border border-default bg-elevated/50 px-3 py-2.5 font-mono text-xs leading-relaxed whitespace-pre-wrap break-all text-toned"
                    translate="no"
                    >{{ embedSnippet }}</pre>
            </div>
        </template>
        <template #footer>
            <UButton
                v-if="isAdmin"
                label="Manage host apps"
                icon="i-lucide-settings"
                color="neutral"
                variant="outline"
                to="/settings/embedding"
            />
            <UButton label="Done" class="ms-auto" @click="embedOpen = false" />
        </template>
    </UModal>
</template>
