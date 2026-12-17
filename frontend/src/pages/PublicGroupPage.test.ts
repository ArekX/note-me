import { beforeEach, describe, expect, it, vi } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { ApiError, api } from "@/lib/api";
import PublicGroupPage from "./PublicGroupPage.vue";

const push = vi.fn();
vi.mock("vue-router", () => ({
    useRoute: () => ({ name: "public-group", params: {} }),
    useRouter: () => ({ push }),
}));

const render = async (props: { identifier: string; noteId?: string }) => {
    const wrapper = mount(PublicGroupPage, { props });
    await flushPromises();
    await vi.waitFor(() =>
        expect(wrapper.find('[aria-busy="true"]').exists()).toBe(false),
    );
    return wrapper;
};

describe("PublicGroupPage", () => {
    beforeEach(() => {
        push.mockClear();
        vi.spyOn(api, "getPublicGroup").mockImplementation(
            async (identifier) => {
                if (identifier !== "link") {
                    throw new ApiError(404, "Group not found.");
                }
                return { id: 1, name: "Handbook", user_name: "Administrator" };
            },
        );
        vi.spyOn(api, "getPublicGroupTree").mockImplementation(
            async (_, groupId) =>
                groupId === 1
                    ? [
                          {
                              type: "note",
                              id: 5,
                              name: "Welcome",
                              is_encrypted: 0,
                              has_children: 0,
                          },
                      ]
                    : [],
        );
        vi.spyOn(api, "getPublicGroupNote").mockImplementation(
            async (_, noteId) => ({
                id: noteId,
                title: "Welcome",
                note: "Hello there",
                is_encrypted: false,
                is_wide: true,
                tags: [],
                updated_at: 0,
                user_name: "Administrator",
            }),
        );
    });

    it("shows the group tree and asks to open a note", async () => {
        const wrapper = await render({ identifier: "link" });
        await vi.waitFor(() => expect(wrapper.text()).toContain("Welcome"));
        expect(wrapper.text()).toContain("Handbook");
        expect(wrapper.text()).toContain("Open a note to read it.");

        await wrapper
            .findAll(".group-item-container")
            .find((item) => item.text() === "Welcome")!
            .trigger("click");
        expect(push).toHaveBeenCalledWith({
            name: "public-group",
            params: { identifier: "link", noteId: 5 },
        });
    });

    it("shows the chosen note and hides the tree on request", async () => {
        const wrapper = await render({ identifier: "link", noteId: "5" });
        await vi.waitFor(() => expect(wrapper.text()).toContain("Hello there"));
        expect(document.title).toBe("NoteMe - Welcome");

        await wrapper.get('button[title="Hide groups"]').trigger("click");
        expect(wrapper.find("aside").exists()).toBe(false);
        await wrapper.get('button[title="Show Handbook"]').trigger("click");
        expect(wrapper.find("aside").exists()).toBe(true);
    });

    it("explains a missing link", async () => {
        const wrapper = await render({ identifier: "nope" });
        expect(wrapper.text()).toContain("Group not found.");
    });
});
