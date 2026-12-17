<script setup lang="ts">
import { computed, onMounted } from "vue";
import ReadOnlyTreeItem from "@/components/tree/ReadOnlyTreeItem.vue";
import { useReadOnlyTree } from "@/composables/useReadOnlyTree";
import { api } from "@/lib/api";
import type { PublicGroup, TreeRecord } from "@/types/records";

const props = defineProps<{
    identifier: string;
    group: PublicGroup;
    activeNoteId: number | null;
}>();
const emit = defineEmits<{ openNote: [noteId: number]; error: [] }>();

const root = computed<TreeRecord>(() => ({
    type: "group",
    id: props.group.id,
    name: props.group.name,
    is_encrypted: 0,
    has_children: 1,
}));

const tree = useReadOnlyTree(
    props.group.id,
    (groupId) => api.getPublicGroupTree(props.identifier, groupId),
    () => emit("error"),
);

onMounted(() => tree.reload());
</script>

<template>
    <ReadOnlyTreeItem
        :record="root"
        :tree="tree"
        :active-note-id="activeNoteId"
        :open-note="(noteId) => emit('openNote', noteId)"
    />
</template>
