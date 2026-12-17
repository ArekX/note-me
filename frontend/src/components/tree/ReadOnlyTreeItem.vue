<script setup lang="ts">
import { computed } from "vue";
import Icon from "@/components/Icon.vue";
import TreeItemIcon from "./TreeItemIcon.vue";
import type { ReadOnlyTree } from "@/composables/useReadOnlyTree";
import { nodeFromRecord } from "@/stores/tree-nodes";
import type { TreeRecord } from "@/types/records";

const props = defineProps<{
    record: TreeRecord;
    tree: ReadOnlyTree;
    activeNoteId: number | null;
    openNote: (noteId: number) => void;
}>();

const isGroup = computed(() => props.record.type === "group");
const isOpen = computed(
    () => isGroup.value && props.tree.isOpen(props.record.id),
);
const isActive = computed(
    () => !isGroup.value && props.activeNoteId === props.record.id,
);
const iconNode = computed(() => nodeFromRecord(props.record));

const handleClick = () => {
    if (!isGroup.value) {
        props.openNote(props.record.id);
    } else if (props.record.has_children) {
        void props.tree.toggle(props.record.id);
    }
};
</script>

<template>
    <div class="group-item-container select-none" @click.stop="handleClick">
        <div
            :class="[
                'relative group-item cursor-pointer',
                isActive ? 'bg-sky-700/50' : 'hover:bg-surface-2',
            ]"
            :title="record.name"
        >
            <div
                v-if="tree.loading.includes(record.id) && isGroup"
                class="absolute inset-y-0 right-0 flex items-center pl-2 pr-2 text-muted"
            >
                <Icon name="loader-alt" animation="spin" />
            </div>
            <span class="group-item-name px-2">
                <TreeItemIcon
                    add-class="pt-0.5"
                    :node="iconNode"
                    :is-open="isOpen"
                />
                {{ " " }}
                <span class="name-text">{{ record.name }}</span>
            </span>
        </div>
        <div v-if="isOpen" class="group-item-children">
            <ReadOnlyTreeItem
                v-for="child in tree.children[record.id] ?? []"
                :key="`${child.type}-${child.id}`"
                :record="child"
                :tree="tree"
                :active-note-id="activeNoteId"
                :open-note="openNote"
            />
        </div>
    </div>
</template>
