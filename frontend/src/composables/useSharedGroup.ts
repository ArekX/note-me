import { readonly, ref } from "vue";
import { restore, store } from "@/lib/local-storage";
import type { SharedGroupRecord } from "@/types/records";

export type OpenSharedGroup = Pick<
    SharedGroupRecord,
    "id" | "name" | "user_name"
>;

const STORAGE_KEY = "sharedGroup";

const current = ref<OpenSharedGroup | null>(
    restore<OpenSharedGroup>(STORAGE_KEY),
);

// The shared group browsed in the Shared with me panel; it survives a reload.
export const useSharedGroup = () => ({
    current: readonly(current),
    enter: ({ id, name, user_name }: OpenSharedGroup) => {
        current.value = { id, name, user_name };
        store(STORAGE_KEY, current.value);
    },
    exit: () => {
        current.value = null;
        store(STORAGE_KEY, null);
    },
});
