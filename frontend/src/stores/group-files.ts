import { ref } from "vue";
import { defineStore } from "pinia";
import { useSocketStore } from "./socket";
import { useToastStore } from "./toast";
import type {
    GroupFilesPublicFailed,
    GroupFilesPublicFinished,
    GroupFrontendResponse,
    SetGroupFilesPublicMessage,
    SetGroupFilesPublicResponse,
} from "@/types/messages";

// The job outlives the share dialog, so its result is a toast.
export const useGroupFilesStore = defineStore("group-files", () => {
    const toastStore = useToastStore();
    const running = ref<number[]>([]);

    const stop = (groupId: number) => {
        running.value = running.value.filter((id) => id !== groupId);
    };

    const finished = (event: GroupFilesPublicFinished) => {
        stop(event.group_id);
        toastStore.addMessage({
            type: "success",
            text: `Files linked in ${event.note_count} ${event.note_count === 1 ? "note" : "notes"} are now ${event.is_public ? "public" : "private"}.`,
        });
    };

    const failed = (event: GroupFilesPublicFailed) => {
        stop(event.group_id);
        toastStore.addMessage({ type: "error", text: event.message });
    };

    let listening: Promise<void> | null = null;
    const listen = async () => {
        (await useSocketStore().getService()).listen<GroupFrontendResponse>({
            groups: {
                groupFilesPublicFinished: finished,
                groupFilesPublicFailed: failed,
            },
        });
    };

    const isRunning = (groupId: number) => running.value.includes(groupId);

    const start = async (groupId: number, isPublic: boolean) => {
        await (listening ??= listen());
        running.value = [...running.value, groupId];
        try {
            await (
                await useSocketStore().getService()
            ).sendMessage<
                SetGroupFilesPublicMessage,
                SetGroupFilesPublicResponse
            >("groups", "setGroupFilesPublic", {
                data: { group_id: groupId, is_public: isPublic },
                expect: "setGroupFilesPublicResponse",
            });
        } catch (error) {
            stop(groupId);
            toastStore.reportError(error);
        }
    };

    return { running, isRunning, start };
});
