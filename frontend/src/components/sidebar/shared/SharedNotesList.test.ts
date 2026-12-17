import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { mockControl } from "@/test/mock-backend";
import { useSharedGroup } from "@/composables/useSharedGroup";
import { useSocketStore } from "@/stores/socket";
import { useToastStore } from "@/stores/toast";
import SharedGroupView from "./SharedGroupView.vue";
import SharedNotesList from "./SharedNotesList.vue";

const push = vi.fn();
vi.mock("vue-router", () => ({
    useRoute: () => ({ name: "note-shared", params: { id: "21" } }),
    useRouter: () => ({ push }),
}));

const sharedGroup = {
    id: 20,
    share_id: 1,
    name: "Team handbook",
    user_name: "Marko Marković",
    created_at: Math.floor(Date.now() / 1000) - 60,
};

describe("shared groups", () => {
    beforeEach(async () => {
        vi.stubGlobal(
            "IntersectionObserver",
            class {
                observe() {}
                disconnect() {}
            },
        );
        mockControl.state.sharedGroups = [sharedGroup];
        mockControl.state.sharedGroupTrees = {
            20: [
                {
                    type: "group",
                    id: 22,
                    name: "Onboarding",
                    is_encrypted: 0,
                    has_children: 1,
                },
                {
                    type: "note",
                    id: 21,
                    name: "Welcome",
                    is_encrypted: 0,
                    has_children: 0,
                },
            ],
            22: [
                {
                    type: "note",
                    id: 23,
                    name: "First day",
                    is_encrypted: 0,
                    has_children: 0,
                },
            ],
        };
        await useSocketStore().connect();
    });

    afterEach(() => {
        useSocketStore().disconnect();
        useSharedGroup().exit();
        push.mockClear();
    });

    it("lists shared groups above shared notes and opens one", async () => {
        const wrapper = mount(SharedNotesList);
        await vi.waitFor(() =>
            expect(wrapper.text()).toContain("Team handbook"),
        );
        expect(wrapper.text()).toContain("by Marko Marković");

        await wrapper.findAll(".cursor-pointer")[0]!.trigger("click");
        expect(useSharedGroup().current.value).toEqual({
            id: 20,
            name: "Team handbook",
            user_name: "Marko Marković",
        });
    });

    it("browses the shared group and exits back to the list", async () => {
        useSharedGroup().enter(sharedGroup);
        const wrapper = mount(SharedGroupView, {
            props: { group: useSharedGroup().current.value! },
        });
        await vi.waitFor(() => expect(wrapper.text()).toContain("Welcome"));
        expect(wrapper.text()).not.toContain("First day");

        const welcome = wrapper
            .findAll(".group-item")
            .find((item) => item.text() === "Welcome")!;
        expect(welcome.classes()).toContain("bg-sky-700/50");

        await wrapper
            .findAll(".group-item-container")
            .find((item) => item.text().startsWith("Onboarding"))!
            .trigger("click");
        await vi.waitFor(() => expect(wrapper.text()).toContain("First day"));

        await wrapper
            .findAll(".group-item-container")
            .find((item) => item.text() === "First day")!
            .trigger("click");
        expect(push).toHaveBeenCalledWith({
            name: "note-shared",
            params: { id: 23 },
        });

        await wrapper
            .get('button[title="Back to Shared with me"]')
            .trigger("click");
        expect(useSharedGroup().current.value).toBeNull();
    });

    it("leaves a group that is no longer shared", async () => {
        useSharedGroup().enter({ id: 99, name: "Gone", user_name: "Marko" });
        mount(SharedGroupView, {
            props: { group: useSharedGroup().current.value! },
        });
        await flushPromises();
        await vi.waitFor(() =>
            expect(useSharedGroup().current.value).toBeNull(),
        );
        expect(useToastStore().messages.map((m) => m.text)).toContain(
            'Group "Gone" is no longer shared with you.',
        );
    });
});
