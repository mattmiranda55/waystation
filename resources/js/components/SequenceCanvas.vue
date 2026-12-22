<script setup lang="ts">
import { computed, useTemplateRef } from 'vue';

import FlowCanvas from '@/components/FlowCanvas.vue';
import { taskTypes } from '@/lib/format';
import { place, type Box } from '@/lib/flow';
import {
    ownsSubject,
    pickedVersion,
    previousSubject,
    stepMeta,
    stepPositions,
    usesTemplate,
    type BankTemplate,
    type Step,
} from '@/lib/sequences';

const props = defineProps<{
    steps: Step[];
    templates: BankTemplate[];
}>();

const emit = defineEmits<{
    edit: [index: number];
    remove: [index: number];
    add: [at: number, type: Step['type']];
}>();

const nodeWidth = 288;
const startHeight = 64;
const stepHeight = 84;
const waitWidth = 216;
const waitHeight = 36;
const gap = 72;
const endHeight = 36;

function addItems(at: number) {
    return (['email', 'wait', 'task'] as const).map((type) => ({
        label: stepMeta[type].label,
        icon: stepMeta[type].icon,
        onSelect: () => emit('add', at, type),
    }));
}

const layout = computed(() => {
    const positions = stepPositions(props.steps);
    const nodes: { step: Step; index: number; box: Box; title: string; detail: string; missing: boolean }[] = [];
    const links: string[] = [];
    const inserts: { y: number; at: number; label: string }[] = [];

    let cursor = startHeight;
    const line = (at: number) => {
        links.push(`M 0 ${cursor} L 0 ${cursor + gap}`);
        const before = props.steps[at - 1];
        let label = 'Add a step at the start';
        if (before) {
            label =
                before.type === 'wait'
                    ? 'Add a step after the wait'
                    : `Add a step after step ${positions[at - 1].number}`;
        }
        inserts.push({ y: cursor + gap / 2, at, label });
        cursor += gap;
    };

    props.steps.forEach((step, index) => {
        line(index);
        const { number, day } = positions[index];
        if (step.type === 'wait') {
            const title = `Wait ${step.days} business ${step.days === 1 ? 'day' : 'days'}`;
            nodes.push({
                step,
                index,
                box: { x: 0, y: cursor, w: waitWidth, h: waitHeight },
                title,
                detail: '',
                missing: false,
            });
            cursor += waitHeight;
            return;
        }

        let title = '';
        let missing = false;
        if (step.type === 'email' && usesTemplate(step)) {
            const picked = pickedVersion(step, props.templates);
            title = picked ? `${picked.template.name}, version ${picked.version.number}` : 'No template';
            missing = picked === null;
        } else if (step.type === 'email') {
            title = ownsSubject(props.steps, step, index)
                ? step.subject
                : `Re: ${previousSubject(props.steps, index, props.templates)}`;
            missing = ownsSubject(props.steps, step, index) && step.subject.trim() === '';
        } else {
            title = step.title;
            missing = step.title.trim() === '';
        }
        let kind = step.type === 'email' ? 'Email' : taskTypes[step.task_type].label;
        if (step.type === 'email' && step.fillable) {
            kind = 'Fillable email';
        }
        nodes.push({
            step,
            index,
            box: { x: 0, y: cursor, w: nodeWidth, h: stepHeight },
            title: missing && title.trim() === '' ? (step.type === 'email' ? 'No subject' : 'No title') : title,
            detail: `Step ${number} · ${kind} · Business day ${day}`,
            missing,
        });
        cursor += stepHeight;
    });
    line(props.steps.length);

    return { nodes, links, inserts, end: cursor, half: nodeWidth / 2, height: cursor + endHeight };
});

const flow = useTemplateRef('flow');

defineExpose({ fit: () => flow.value?.fit() });
</script>

<template>
    <FlowCanvas ref="flow" :half="layout.half" :height="layout.height" :links="layout.links">
        <div
            class="absolute flex flex-col justify-center gap-0.5 rounded-lg border border-default bg-elevated px-4 shadow-sm"
            :style="place({ x: 0, y: 0, w: nodeWidth, h: startHeight })"
        >
            <div class="flex items-center gap-2 text-xs font-medium text-muted">
                <UIcon name="i-lucide-play" class="size-3.5" />
                Start
            </div>
            <div class="text-sm font-medium text-highlighted">Contact is enrolled</div>
        </div>

        <UDropdownMenu v-for="insert in layout.inserts" :key="insert.y" :items="addItems(insert.at)">
            <UButton
                icon="i-lucide-plus"
                size="xs"
                color="neutral"
                variant="outline"
                class="absolute -translate-x-1/2 -translate-y-1/2 rounded-full bg-default"
                :style="{ left: '0px', top: `${insert.y}px` }"
                :aria-label="insert.label"
            />
        </UDropdownMenu>

        <div v-for="node in layout.nodes" :key="node.step.id" class="group absolute" :style="place(node.box)">
            <button
                v-if="node.step.type === 'wait'"
                type="button"
                class="flex size-full cursor-pointer items-center justify-center gap-2 rounded-full border border-dashed border-accented bg-default px-4 text-xs text-muted hover:border-primary hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary"
                :aria-label="`Edit ${node.title.toLowerCase()}`"
                @click="emit('edit', node.index)"
            >
                <UIcon :name="stepMeta.wait.icon" class="size-3.5" />
                {{ node.title }}
            </button>
            <button
                v-else
                type="button"
                class="flex size-full cursor-pointer flex-col justify-center gap-0.5 rounded-lg border border-default bg-elevated px-4 text-left shadow-sm hover:border-accented focus-visible:outline-2 focus-visible:outline-primary"
                :aria-label="`Edit ${node.detail.split(' · ')[0].toLowerCase()}`"
                @click="emit('edit', node.index)"
            >
                <span class="flex items-center gap-2 text-xs font-medium text-muted">
                    <UIcon :name="stepMeta[node.step.type].icon" class="size-3.5" />
                    {{ node.detail }}
                </span>
                <span
                    class="truncate pr-6 text-sm font-medium"
                    :class="node.missing ? 'text-warning' : 'text-highlighted'"
                >
                    {{ node.title }}
                </span>
            </button>
            <UButton
                icon="i-lucide-trash-2"
                size="xs"
                color="neutral"
                variant="ghost"
                class="absolute top-1/2 -translate-y-1/2 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100"
                :class="node.step.type === 'wait' ? '-right-9' : 'right-2'"
                :aria-label="
                    node.step.type === 'wait' ? 'Delete wait' : `Delete ${node.detail.split(' · ')[0].toLowerCase()}`
                "
                @click="emit('remove', node.index)"
            />
        </div>

        <div
            class="absolute flex items-center justify-center rounded-full border border-default bg-elevated text-xs font-medium text-muted"
            :style="place({ x: 0, y: layout.end, w: 72, h: endHeight })"
        >
            End
        </div>
    </FlowCanvas>
</template>
