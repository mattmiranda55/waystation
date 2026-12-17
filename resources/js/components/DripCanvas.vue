<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from 'vue';

import { timing, type DelayUnit, type StartType } from '@/lib/drips';
import { describeRules, type Field, type Rules } from '@/lib/rules';

export interface CanvasEmail {
    id: number;
    delay_amount: number;
    delay_unit: DelayUnit;
    delay_minutes: number;
    subject: string;
    template_id: number | null;
    condition: Rules | null;
    variant_kind: 'email' | 'sections';
    variant_subject: string;
    variant_template_id: number | null;
}

const props = defineProps<{
    emails: CanvasEmail[];
    startType: StartType;
    start: string;
    fields: Field[];
    templates: { id: number; name: string }[];
    locked: boolean;
}>();

const emit = defineEmits<{
    edit: [email: CanvasEmail];
    remove: [email: CanvasEmail, position: number];
    add: [after: CanvasEmail | null];
}>();

const nodeWidth = 288;
const startHeight = 76;
const emailHeight = 84;
const conditionHeight = 76;
const variantWidth = 248;
const variantHeight = 92;
const lane = variantWidth / 2 + 24;
const gap = 104;
const branchGap = 56;
const joinGap = 40;
const endHeight = 36;

type Box = { x: number; y: number; w: number; h: number };

function templateName(id: number | null) {
    return props.templates.find((template) => template.id === id)?.name;
}

function span(minutes: number) {
    const units: [number, string][] = [
        [7 * 24 * 60, 'week'],
        [24 * 60, 'day'],
        [60, 'hour'],
    ];
    const [size, unit] = units.find(([size]) => minutes % size === 0) || [1, 'minute'];
    const amount = minutes / size;

    return `${amount} ${amount === 1 ? unit : `${unit}s`}`;
}

function gapLabel(previous: CanvasEmail, email: CanvasEmail) {
    const minutes = email.delay_minutes - previous.delay_minutes;
    return minutes === 0 ? 'At the same time' : `${span(minutes)} later`;
}

function variantSides(email: CanvasEmail) {
    const sections = email.variant_kind === 'sections';
    const shared = templateName(email.template_id) || 'No template';
    const matches = sections ? `${shared} · {{#matches}}` : templateName(email.variant_template_id) || 'No template';
    const fallback = sections ? `${shared} · {{#default}}` : shared;

    return [
        {
            x: -lane,
            label: 'Matches',
            color: 'primary' as const,
            subject: sections ? email.subject : email.variant_subject,
            detail: matches,
        },
        { x: lane, label: 'Default', color: 'neutral' as const, subject: email.subject, detail: fallback },
    ];
}

const layout = computed(() => {
    const emails: { email: CanvasEmail; position: number; box: Box }[] = [];
    const conditions: { email: CanvasEmail; position: number; box: Box }[] = [];
    const variants: (ReturnType<typeof variantSides>[number] & { email: CanvasEmail; position: number; box: Box })[] =
        [];
    const joins: { x: number; y: number }[] = [];
    const links: string[] = [];
    const inserts: { y: number; label: string | null; after: CanvasEmail | null; position: number }[] = [];

    let cursor = startHeight;
    const line = (from: number, label: string | null, after: CanvasEmail | null, position: number) => {
        links.push(`M 0 ${from} L 0 ${from + gap}`);
        inserts.push({ y: from + gap / 2, label, after, position });
        return from + gap;
    };

    props.emails.forEach((email, index) => {
        const position = index + 1;
        const previous = props.emails[index - 1];
        const label = previous
            ? gapLabel(previous, email)
            : timing(props.startType, email.delay_amount, email.delay_unit, email.delay_minutes);
        const top = line(cursor, label, previous || null, index);

        if (!email.condition) {
            emails.push({ email, position, box: { x: 0, y: top, w: nodeWidth, h: emailHeight } });
            cursor = top + emailHeight;
            return;
        }

        conditions.push({ email, position, box: { x: 0, y: top, w: nodeWidth, h: conditionHeight } });
        const split = top + conditionHeight;
        const variantTop = split + branchGap;
        const bottom = variantTop + variantHeight;
        const join = bottom + joinGap;
        for (const side of variantSides(email)) {
            variants.push({
                ...side,
                email,
                position,
                box: { x: side.x, y: variantTop, w: variantWidth, h: variantHeight },
            });
            links.push(`M 0 ${split} C 0 ${split + 32}, ${side.x} ${variantTop - 32}, ${side.x} ${variantTop}`);
            links.push(`M ${side.x} ${bottom} C ${side.x} ${bottom + 24}, 0 ${join - 24}, 0 ${join}`);
        }
        joins.push({ x: 0, y: join });
        cursor = join;
    });

    const last = props.emails[props.emails.length - 1];
    const end = line(cursor, null, last || null, props.emails.length);
    const half = Math.max(nodeWidth / 2, lane + variantWidth / 2);

    return { emails, conditions, variants, joins, links, inserts, end, half, height: end + endHeight };
});

const viewport = useTemplateRef<HTMLDivElement>('viewport');
const x = ref(0);
const y = ref(24);
const scale = ref(1);
const dragging = ref(false);
let drag = { pointer: 0, x: 0, y: 0 };

function clamp(value: number) {
    return Math.min(1.5, Math.max(0.3, value));
}

function zoomAt(factor: number, pointX: number, pointY: number) {
    const next = clamp(scale.value * factor);
    x.value = pointX - (pointX - x.value) * (next / scale.value);
    y.value = pointY - (pointY - y.value) * (next / scale.value);
    scale.value = next;
}

function zoomBy(factor: number) {
    const el = viewport.value;
    if (el) {
        zoomAt(factor, el.clientWidth / 2, el.clientHeight / 2);
    }
}

function fit() {
    const el = viewport.value;
    if (!el) {
        return;
    }
    const width = layout.value.half * 2 + 96;
    const height = layout.value.height + 96;
    scale.value = clamp(Math.min(1, el.clientWidth / width, el.clientHeight / height));
    x.value = el.clientWidth / 2;
    y.value = Math.max(48 * scale.value, (el.clientHeight - layout.value.height * scale.value) / 2);
}

function wheel(event: WheelEvent) {
    const el = viewport.value;
    if (!el) {
        return;
    }
    if (event.ctrlKey || event.metaKey) {
        const rect = el.getBoundingClientRect();
        zoomAt(Math.exp(-event.deltaY / 300), event.clientX - rect.left, event.clientY - rect.top);
        return;
    }
    x.value -= event.deltaX;
    y.value -= event.deltaY;
}

function pointerDown(event: PointerEvent) {
    if (event.button !== 0 || (event.target as HTMLElement).closest('button, a')) {
        return;
    }
    drag = { pointer: event.pointerId, x: event.clientX - x.value, y: event.clientY - y.value };
    dragging.value = true;
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
}

function pointerMove(event: PointerEvent) {
    if (dragging.value && drag.pointer === event.pointerId) {
        x.value = event.clientX - drag.x;
        y.value = event.clientY - drag.y;
    }
}

function pointerUp(event: PointerEvent) {
    if (drag.pointer === event.pointerId) {
        dragging.value = false;
    }
}

function place(box: Box) {
    return { left: `${box.x - box.w / 2}px`, top: `${box.y}px`, width: `${box.w}px`, height: `${box.h}px` };
}

onMounted(fit);

defineExpose({ fit });
</script>

<template>
    <div
        ref="viewport"
        class="relative size-full touch-none overflow-hidden bg-default select-none"
        :class="dragging ? 'cursor-grabbing' : 'cursor-grab'"
        :style="{
            backgroundImage: 'radial-gradient(var(--ui-border-accented) 1px, transparent 1px)',
            backgroundSize: `${20 * scale}px ${20 * scale}px`,
            backgroundPosition: `${x}px ${y}px`,
        }"
        @wheel.prevent="wheel"
        @pointerdown="pointerDown"
        @pointermove="pointerMove"
        @pointerup="pointerUp"
        @pointercancel="pointerUp"
    >
        <div
            class="absolute top-0 left-0 origin-top-left"
            :style="{ transform: `translate(${x}px, ${y}px) scale(${scale})` }"
        >
            <svg
                class="absolute overflow-visible text-(--ui-border-accented)"
                :style="{ left: `${-layout.half}px`, top: '0px' }"
                :width="layout.half * 2"
                :height="layout.height"
                aria-hidden="true"
            >
                <g :transform="`translate(${layout.half} 0)`" fill="none" stroke="currentColor" stroke-width="1.5">
                    <path v-for="(d, index) in layout.links" :key="index" :d="d" />
                </g>
            </svg>

            <div
                class="absolute flex flex-col justify-center gap-0.5 rounded-lg border border-default bg-elevated px-4 shadow-sm"
                :style="place({ x: 0, y: 0, w: nodeWidth, h: startHeight })"
            >
                <div class="flex items-center gap-2 text-xs font-medium text-muted">
                    <UIcon name="i-lucide-play" class="size-3.5" />
                    Start
                </div>
                <div class="truncate text-sm font-medium text-highlighted">{{ start }}</div>
            </div>

            <template v-for="insert in layout.inserts" :key="insert.y">
                <div
                    v-if="insert.label"
                    class="absolute -translate-y-1/2 text-xs whitespace-nowrap text-muted"
                    :style="{ left: '22px', top: `${insert.y}px` }"
                >
                    {{ insert.label }}
                </div>
                <UButton
                    v-if="!locked"
                    icon="i-lucide-plus"
                    size="xs"
                    color="neutral"
                    variant="outline"
                    class="absolute -translate-x-1/2 -translate-y-1/2 rounded-full bg-default"
                    :style="{ left: '0px', top: `${insert.y}px` }"
                    :aria-label="
                        insert.after ? `Add an email after email ${insert.position}` : 'Add an email at the start'
                    "
                    @click="emit('add', insert.after)"
                />
            </template>

            <div
                v-for="node in layout.emails"
                :key="`email-${node.email.id}`"
                class="group absolute"
                :style="place(node.box)"
            >
                <button
                    type="button"
                    class="flex size-full cursor-pointer flex-col justify-center gap-0.5 rounded-lg border border-default bg-elevated px-4 text-left shadow-sm hover:border-accented focus-visible:outline-2 focus-visible:outline-primary disabled:cursor-default"
                    :disabled="locked"
                    :aria-label="`Edit email ${node.position}`"
                    @click="emit('edit', node.email)"
                >
                    <span class="flex items-center gap-2 text-xs font-medium text-muted">
                        <UIcon name="i-lucide-mail" class="size-3.5" />
                        Email {{ node.position }}
                    </span>
                    <span class="truncate pr-6 text-sm font-medium text-highlighted">{{ node.email.subject }}</span>
                    <span v-if="templateName(node.email.template_id)" class="truncate text-xs text-muted">
                        {{ templateName(node.email.template_id) }}
                    </span>
                    <span v-else class="text-xs text-warning">No template</span>
                </button>
                <UButton
                    v-if="!locked"
                    icon="i-lucide-trash-2"
                    size="xs"
                    color="neutral"
                    variant="ghost"
                    class="absolute top-2 right-2 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100"
                    :aria-label="`Remove email ${node.position}`"
                    @click="emit('remove', node.email, node.position)"
                />
            </div>

            <div
                v-for="node in layout.conditions"
                :key="`condition-${node.email.id}`"
                class="group absolute"
                :style="place(node.box)"
            >
                <button
                    type="button"
                    class="flex size-full cursor-pointer flex-col justify-center gap-0.5 rounded-lg border border-primary/40 bg-elevated px-4 text-left shadow-sm hover:border-primary focus-visible:outline-2 focus-visible:outline-primary disabled:cursor-default"
                    :disabled="locked"
                    :aria-label="`Edit email ${node.position}`"
                    @click="emit('edit', node.email)"
                >
                    <span class="flex items-center gap-2 text-xs font-medium text-muted">
                        <UIcon name="i-lucide-git-branch" class="size-3.5" />
                        Email {{ node.position }}
                    </span>
                    <span class="line-clamp-2 pr-6 text-sm font-medium text-highlighted">
                        If {{ node.email.condition ? describeRules(node.email.condition, fields) : '' }}
                    </span>
                </button>
                <UButton
                    v-if="!locked"
                    icon="i-lucide-trash-2"
                    size="xs"
                    color="neutral"
                    variant="ghost"
                    class="absolute top-2 right-2 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100"
                    :aria-label="`Remove email ${node.position}`"
                    @click="emit('remove', node.email, node.position)"
                />
            </div>

            <button
                v-for="node in layout.variants"
                :key="`variant-${node.email.id}-${node.label}`"
                type="button"
                class="absolute flex cursor-pointer flex-col justify-center gap-1 rounded-lg border border-default bg-elevated px-4 text-left shadow-sm hover:border-accented focus-visible:outline-2 focus-visible:outline-primary disabled:cursor-default"
                :style="place(node.box)"
                :disabled="locked"
                :aria-label="`Edit email ${node.position}, ${node.label}`"
                @click="emit('edit', node.email)"
            >
                <UBadge :label="node.label" :color="node.color" variant="subtle" size="sm" class="self-start" />
                <span class="truncate text-sm font-medium text-highlighted">{{ node.subject }}</span>
                <span
                    class="truncate text-xs"
                    :class="node.detail.startsWith('No template') ? 'text-warning' : 'text-muted'"
                >
                    {{ node.detail }}
                </span>
            </button>

            <span
                v-for="join in layout.joins"
                :key="`join-${join.y}`"
                class="absolute size-2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-(--ui-border-accented)"
                :style="{ left: `${join.x}px`, top: `${join.y}px` }"
            />

            <div
                class="absolute flex items-center justify-center rounded-full border border-default bg-elevated text-xs font-medium text-muted"
                :style="place({ x: 0, y: layout.end, w: 72, h: endHeight })"
            >
                End
            </div>
        </div>

        <div
            class="absolute bottom-3 left-3 flex items-center gap-1 rounded-md border border-default bg-default p-1 shadow-sm"
        >
            <UButton
                icon="i-lucide-minus"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Zoom out"
                @click="zoomBy(1 / 1.2)"
            />
            <span class="w-10 text-center text-xs text-muted tabular-nums">{{ Math.round(scale * 100) }}%</span>
            <UButton
                icon="i-lucide-plus"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Zoom in"
                @click="zoomBy(1.2)"
            />
            <UButton
                icon="i-lucide-scan"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Fit to view"
                @click="fit"
            />
        </div>
    </div>
</template>
