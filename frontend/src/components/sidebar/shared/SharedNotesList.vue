<script setup lang="ts">
import { onMounted, ref } from "vue";
import SidebarList from "@/components/sidebar/SidebarList.vue";
import SharedGroupItem from "./SharedGroupItem.vue";
import SharedNoteItem from "./SharedNoteItem.vue";
import { useLoadMore } from "@/composables/useLoadMore";
import { useDataChanges } from "@/composables/useDataChanges";
import { useSharedGroup } from "@/composables/useSharedGroup";
import { useWebsocketService } from "@/composables/useWebsocketService";
import { useToastStore } from "@/stores/toast";
import type {
    FindSharedGroupsMessage,
    FindSharedGroupsResponse,
    FindSharedNotesMessage,
    FindSharedNotesResponse,
} from "@/types/messages";
import type { SharedGroupRecord, UserSharedNoteMeta } from "@/types/records";

// The original asked for 5 and expected
// 10 per page, so it never paged (0.46).
const SHARED_PAGE_SIZE = 10;

const list = useLoadMore<UserSharedNoteMeta>({
    limit: SHARED_PAGE_SIZE,
    onLoadMore: async (last) => {
        const { records } = await sendMessage<
            FindSharedNotesMessage,
            FindSharedNotesResponse
        >("notes", "findSharedNotes", {
            data: {
                filters: {
                    fromCreatedAt: last?.created_at,
                    fromShareId: last?.share_id,
                    limit: SHARED_PAGE_SIZE,
                },
            },
            expect: "findSharedNotesResponse",
        });
        return records;
    },
});

const { sendMessage } = useWebsocketService();
const sharedGroup = useSharedGroup();
const groups = ref<SharedGroupRecord[]>([]);

const loadGroups = async () => {
    try {
        groups.value = (
            await sendMessage<
                FindSharedGroupsMessage,
                FindSharedGroupsResponse
            >("groups", "findSharedGroups", {
                expect: "findSharedGroupsResponse",
            })
        ).records;
    } catch (error) {
        useToastStore().reportError(error);
    }
};

useDataChanges(["note", "share"], list.reload, { responses: false });
useDataChanges(["group", "groupShare"], loadGroups, { responses: false });

onMounted(loadGroups);
</script>

<template>
    <SidebarList
        :list="list"
        empty-icon="share-alt"
        :record-key="(record) => record.share_id"
        :show-empty="groups.length === 0"
        @reload="loadGroups"
    >
        <template #switcher><slot name="switcher" /></template>
        <template #search><slot name="search" /></template>
        <template #empty>No notes currently shared with you.</template>
        <template #before>
            <SharedGroupItem
                v-for="group in groups"
                :key="`group-${group.share_id}`"
                :record="group"
                @click="sharedGroup.enter(group)"
            />
        </template>
        <template #default="{ record }">
            <SharedNoteItem :record="record" />
        </template>
    </SidebarList>
</template>
