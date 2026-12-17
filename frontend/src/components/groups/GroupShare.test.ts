import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { mockControl } from "@/test/mock-backend";
import { useSocketStore } from "@/stores/socket";
import { useToastStore } from "@/stores/toast";
import { useUserStore } from "@/stores/user";
import GroupShare from "./GroupShare.vue";

const clickButton = async (wrapper: VueWrapper, text: string) => {
    await wrapper
        .findAll("button")
        .find((b) => b.text() === text)!
        .trigger("click");
    await flushPromises();
};

const mountShare = async (groupId: number) => {
    const wrapper = mount(GroupShare, {
        props: { groupId },
        attachTo: document.body,
    });
    await vi.waitFor(() => expect(wrapper.text()).toContain("Share status"));
    return wrapper;
};

describe("GroupShare", () => {
    beforeEach(async () => {
        // jsdom has no modal dialogs.
        HTMLDialogElement.prototype.showModal = function () {
            this.open = true;
        };
        HTMLDialogElement.prototype.close = function () {
            this.open = false;
        };
        await useSocketStore().connect();
        useUserStore().setSession({
            user: { ...mockControl.state.currentUser },
            permissions: [],
            required_steps: [],
        });
    });

    afterEach(() => {
        useSocketStore().disconnect();
        document.body.innerHTML = "";
    });

    it("shares the group with a user", async () => {
        const wrapper = await mountShare(1);
        expect(wrapper.text()).toContain("Private");
        expect(wrapper.text()).toContain("Protected notes are never shared");

        await wrapper
            .get('input[placeholder="Name or Username"]')
            .setValue("ma");
        await vi.waitFor(() =>
            expect(wrapper.text()).toContain("Marko Marković (marko)"),
        );
        await wrapper
            .get('button[title="Add Marko Marković to selected users"]')
            .trigger("click");
        await vi.waitFor(() =>
            expect(wrapper.text()).toContain("Specific users only"),
        );
        expect(mockControl.state.groupUserShares).toMatchObject([
            { group_id: 1, user_id: 3 },
        ]);
        expect(wrapper.text()).toContain("Group is shared to:");
    });

    it("creates a public group link", async () => {
        const wrapper = await mountShare(1);
        await clickButton(wrapper, "To everyone");
        expect(wrapper.text()).toContain("Public links for this group");

        await clickButton(wrapper, "Create link");
        await vi.waitFor(() =>
            expect(mockControl.state.groupLinkShares).toHaveLength(1),
        );
        const link = mockControl.state.groupLinkShares[0]!;
        await vi.waitFor(() =>
            expect(
                wrapper
                    .find(`a[href="/public/group/${link.identifier}"]`)
                    .exists(),
            ).toBe(true),
        );
        expect(wrapper.text()).toContain("Share status: Public");
    });

    it("makes the files of the group public in the background", async () => {
        const wrapper = await mountShare(4);
        await clickButton(wrapper, "Files");
        await clickButton(wrapper, "Make files public");

        await vi.waitFor(() =>
            expect(useToastStore().messages.map((m) => m.text)).toContain(
                "Files linked in 1 note are now public.",
            ),
        );
        expect(wrapper.text()).toContain("Make files private");
    });
});
