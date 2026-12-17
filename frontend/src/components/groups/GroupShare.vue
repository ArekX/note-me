<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import Button from "@/components/Button.vue";
import ButtonGroup from "@/components/ButtonGroup.vue";
import Dialog from "@/components/Dialog.vue";
import Skeleton from "@/components/Skeleton.vue";
import ShareLinks from "@/components/notes/windows/share/ShareLinks.vue";
import ShareToUsers from "@/components/notes/windows/share/ShareToUsers.vue";
import GroupFilesVisibility from "./GroupFilesVisibility.vue";
import { useDataChanges } from "@/composables/useDataChanges";
import { useLoader } from "@/composables/useLoader";
import { useWebsocketService } from "@/composables/useWebsocketService";
import type { ShareTarget } from "@/lib/share-target";
import { useToastStore } from "@/stores/toast";
import type {
    GetGroupShareDataMessage,
    GetGroupShareDataResponse,
} from "@/types/messages";
import type { PickUserRecord, PublicGroupShareRecord } from "@/types/records";

type Tab = "toUsers" | "toEveryone" | "files";

const tabs: { id: Tab; name: string }[] = [
    { id: "toUsers", name: "To users" },
    { id: "toEveryone", name: "To everyone" },
    { id: "files", name: "Files" },
];

const props = defineProps<{ groupId: number }>();
const emit = defineEmits<{ close: [] }>();

const { sendMessage } = useWebsocketService();
const loader = useLoader(true);
const tab = ref<Tab>("toUsers");
const users = ref<PickUserRecord[]>([]);
const links = ref<PublicGroupShareRecord[]>([]);

const target = computed<ShareTarget>(() => ({
    kind: "group",
    id: props.groupId,
}));

const status = computed(() => {
    if (links.value.length > 0) {
        return "Public";
    }
    return users.value.length > 0 ? "Specific users only" : "Private";
});

const fetchShareData = async () => {
    const response = await sendMessage<
        GetGroupShareDataMessage,
        GetGroupShareDataResponse
    >("groups", "getGroupShareData", {
        data: { group_id: props.groupId },
        expect: "getGroupShareDataResponse",
    });
    users.value = response.users;
    links.value = response.links;
};

const load = loader.wrap(async () => {
    try {
        await fetchShareData();
    } catch (error) {
        useToastStore().reportError(error);
    }
});

// The tabs copy their initial lists, so a change made elsewhere remounts them.
const revision = ref(0);
const refresh = async () => {
    try {
        await fetchShareData();
        revision.value++;
    } catch (error) {
        useToastStore().reportError(error);
    }
};
useDataChanges(["groupShare"], refresh, {
    skipOwnRequests: true,
    matches: (ids) => ids.includes(props.groupId),
});

onMounted(load);
</script>

<template>
    <Dialog
        icon="share-alt"
        can-cancel
        title="Share group"
        class="md:w-3/4 lg:w-2/4 max-md:w-full"
        @cancel="emit('close')"
    >
        <div v-if="loader.running.value">
            <span class="skeleton h-3.5 w-48 mb-4" />
            <span class="skeleton h-9 w-52 rounded-lg" />
            <Skeleton variant="list" :count="2" class="py-4" />
        </div>
        <div v-else>
            <div class="pb-2">
                Share status: <strong>{{ status }}</strong>
            </div>
            <p class="pb-4 text-sm text-muted">
                Everyone you share this group with can read every note in it and
                in its subgroups, including notes added later. Protected notes
                are never shared.
            </p>
            <ButtonGroup
                :items="tabs"
                :active-item="tab"
                @select="tab = $event"
            />
            <div class="pt-4 pb-4">
                <ShareToUsers
                    v-if="tab === 'toUsers'"
                    :key="`users-${revision}`"
                    :target="target"
                    :initial-users="users"
                    @users-changed="(newUsers) => (users = newUsers)"
                />
                <ShareLinks
                    v-else-if="tab === 'toEveryone'"
                    :key="`links-${revision}`"
                    :target="target"
                    :initial-links="links"
                    @links-changed="
                        (newLinks) =>
                            (links = newLinks as PublicGroupShareRecord[])
                    "
                />
                <GroupFilesVisibility v-else :group-id="groupId" />
            </div>
        </div>

        <template #footer>
            <Button color="primary" @click="emit('close')">Close</Button>
        </template>
    </Dialog>
</template>
