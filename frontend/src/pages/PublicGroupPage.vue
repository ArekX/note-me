<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import IconButton from "@/components/IconButton.vue";
import NoItemMessage from "@/components/NoItemMessage.vue";
import Skeleton from "@/components/Skeleton.vue";
import ViewNote from "@/components/notes/ViewNote.vue";
import PublicGroupTree from "@/components/public/PublicGroupTree.vue";
import { useLoader } from "@/composables/useLoader";
import { useResponsiveQuery } from "@/composables/useResponsiveQuery";
import { api } from "@/lib/api";
import type {
    PublicGroup,
    PublicSharedNote,
    ViewNoteRecord,
} from "@/types/records";

// Anonymous, so it never opens the socket.
const props = defineProps<{ identifier: string; noteId?: string }>();

const router = useRouter();
const query = useResponsiveQuery();
const groupLoader = useLoader(true);
const noteLoader = useLoader();
const group = ref<PublicGroup | null>(null);
const groupError = ref("");
const note = ref<PublicSharedNote | null>(null);
const noteError = ref("");
const isTreeOpen = ref(!(query.isMobile() && props.noteId));

const activeNoteId = computed(() =>
    props.noteId ? Number(props.noteId) : null,
);

const record = computed<ViewNoteRecord | null>(() =>
    note.value ? { ...note.value, group_id: null, group_name: null } : null,
);

const errorMessage = (error: unknown, fallback: string) =>
    error instanceof Error ? error.message : fallback;

const loadNote = noteLoader.wrap(async () => {
    note.value = null;
    noteError.value = "";
    if (activeNoteId.value === null) {
        document.title = `NoteMe - ${group.value?.name ?? ""}`;
        return;
    }
    try {
        note.value = await api.getPublicGroupNote(
            props.identifier,
            activeNoteId.value,
        );
        document.title = `NoteMe - ${note.value.title}`;
    } catch (error) {
        noteError.value = errorMessage(error, "Note not found.");
    }
});

const openNote = (noteId: number) => {
    if (query.isMobile()) {
        isTreeOpen.value = false;
    }
    void router.push({
        name: "public-group",
        params: { identifier: props.identifier, noteId },
    });
};

watch(activeNoteId, loadNote);

onMounted(
    groupLoader.wrap(async () => {
        try {
            group.value = await api.getPublicGroup(props.identifier);
        } catch (error) {
            groupError.value = errorMessage(error, "Group not found.");
            return;
        }
        await loadNote();
    }),
);
</script>

<template>
    <div class="min-h-screen flex text-fg">
        <aside
            v-if="isTreeOpen && group"
            class="w-72 shrink-0 h-screen sticky top-0 flex flex-col border-r border-line bg-surface max-md:fixed max-md:inset-0 max-md:w-full max-md:z-20"
        >
            <div
                class="h-14 shrink-0 flex items-center gap-1 pl-4 pr-1.5 border-b border-line"
            >
                <div class="grow min-w-0">
                    <div class="truncate font-semibold">{{ group.name }}</div>
                    <div class="truncate text-xs text-muted">
                        by {{ group.user_name }}
                    </div>
                </div>
                <IconButton
                    icon="chevrons-left"
                    title="Hide groups"
                    @click="isTreeOpen = false"
                />
            </div>
            <div class="grow overflow-auto content-sidebar">
                <PublicGroupTree
                    :identifier="identifier"
                    :group="group"
                    :active-note-id="activeNoteId"
                    @open-note="openNote"
                    @error="groupError = 'Group not found.'"
                />
            </div>
        </aside>

        <main class="grow min-w-0 px-5 py-8 max-md:px-0 max-md:py-0">
            <div
                class="lg:max-xl:w-3/4 xl:w-2/3 mx-auto px-8 py-8 max-md:px-4 rounded-xl max-md:rounded-none border border-line bg-surface"
            >
                <div v-if="!isTreeOpen && group" class="mb-4">
                    <IconButton
                        icon="folder-open"
                        :title="`Show ${group.name}`"
                        @click="isTreeOpen = true"
                    />
                </div>
                <Skeleton
                    v-if="groupLoader.running.value || noteLoader.running.value"
                    variant="note"
                />
                <NoItemMessage v-else-if="groupError" icon="error">{{
                    groupError
                }}</NoItemMessage>
                <NoItemMessage v-else-if="noteError" icon="error">{{
                    noteError
                }}</NoItemMessage>
                <ViewNote
                    v-else-if="record"
                    :record="record"
                    readonly
                    share-mode="everyone"
                    disable-tag-links
                    :author="note!.user_name"
                />
                <NoItemMessage v-else icon="file">
                    Open a note to read it.
                </NoItemMessage>
            </div>
        </main>
    </div>
</template>
