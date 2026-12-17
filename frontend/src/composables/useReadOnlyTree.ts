import { reactive } from "vue";
import type { TreeRecord } from "@/types/records";

export type LoadTreeChildren = (groupId: number) => Promise<TreeRecord[]>;

export interface ReadOnlyTree {
    children: Record<number, TreeRecord[]>;
    open: number[];
    loading: number[];
    isOpen: (groupId: number) => boolean;
    toggle: (groupId: number) => Promise<void>;
    reload: () => Promise<void>;
}

// A group's children load the first time it opens; reload refreshes every
// group loaded so far.
export const useReadOnlyTree = (
    rootId: number,
    loadChildren: LoadTreeChildren,
    onError: (error: unknown, groupId: number) => void,
): ReadOnlyTree => {
    const tree: ReadOnlyTree = reactive({
        children: {},
        open: [rootId],
        loading: [],
        isOpen: (groupId: number) => tree.open.includes(groupId),
        toggle: async (groupId: number) => {
            if (tree.isOpen(groupId)) {
                tree.open = tree.open.filter((id) => id !== groupId);
                return;
            }
            tree.open = [...tree.open, groupId];
            if (!(groupId in tree.children)) {
                await load(groupId);
            }
        },
        reload: async () => {
            const loaded = Object.keys(tree.children).map(Number);
            await Promise.all(
                (loaded.length > 0 ? loaded : [rootId]).map(load),
            );
        },
    });

    const load = async (groupId: number) => {
        tree.loading = [...tree.loading, groupId];
        try {
            tree.children[groupId] = await loadChildren(groupId);
        } catch (error) {
            delete tree.children[groupId];
            tree.open = tree.open.filter((id) => id !== groupId);
            onError(error, groupId);
        } finally {
            tree.loading = tree.loading.filter((id) => id !== groupId);
        }
    };

    return tree;
};
