<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import Icon from "@/components/Icon.vue";
import ReadOnlyTreeItem from "@/components/tree/ReadOnlyTreeItem.vue";
import SwitcherContainer from "@/components/sidebar/SwitcherContainer.vue";
import { useDataChanges } from "@/composables/useDataChanges";
import { useOpenNote } from "@/composables/useOpenNote";
import { useReadOnlyTree } from "@/composables/useReadOnlyTree";
import {
    useSharedGroup,
    type OpenSharedGroup,
} from "@/composables/useSharedGroup";
import { useWebsocketService } from "@/composables/useWebsocketService";
import { redirectTo } from "@/lib/redirect";
import { useToastStore } from "@/stores/toast";
import type {
    GetSharedGroupTreeMessage,
    GetSharedGroupTreeResponse,
} from "@/types/messages";
import type { TreeRecord } from "@/types/records";

const props = defineProps<{ group: OpenSharedGroup }>();

const route = useRoute();
const openNote = useOpenNote();
const sharedGroup = useSharedGroup();
const toastStore = useToastStore();
const { sendMessage } = useWebsocketService();

const root = computed<TreeRecord>(() => ({
    type: "group",
    id: props.group.id,
    name: props.group.name,
    is_encrypted: 0,
    has_children: 1,
}));

const activeNoteId = computed(() =>
    route.name === "note-shared" ? Number(route.params.id) : null,
);

const tree = useReadOnlyTree(
    props.group.id,
    async (groupId) =>
        (
            await sendMessage<
                GetSharedGroupTreeMessage,
                GetSharedGroupTreeResponse
            >("groups", "getSharedGroupTree", {
                data: { group_id: groupId },
                expect: "getSharedGroupTreeResponse",
            })
        ).records,
    (error, groupId) => {
        if (groupId !== props.group.id) {
            toastStore.reportError(error);
            return;
        }
        sharedGroup.exit();
        toastStore.addMessage({
            type: "error",
            text: `Group "${props.group.name}" is no longer shared with you.`,
        });
    },
);

const openSharedNote = (noteId: number) =>
    void openNote(redirectTo.viewSharedNote({ noteId }));

const icons = [
    { name: "Reload", icon: "refresh", onClick: () => void tree.reload() },
    { name: "Back to Shared with me", icon: "exit", onClick: sharedGroup.exit },
];

useDataChanges(["note", "group", "groupShare"], tree.reload, {
    responses: false,
});

onMounted(() => tree.reload());
</script>

<template>
    <SwitcherContainer :icons="icons">
        <span :title="`Shared by ${group.user_name}`">
            <Icon name="share-alt" size="md" /> {{ group.name }}
        </span>
    </SwitcherContainer>
    <slot name="search" />

    <div class="grow overflow-auto content-sidebar">
        <div class="note-container">
            <ReadOnlyTreeItem
                :record="root"
                :tree="tree"
                :active-note-id="activeNoteId"
                :open-note="openSharedNote"
            />
        </div>
    </div>
</template>
