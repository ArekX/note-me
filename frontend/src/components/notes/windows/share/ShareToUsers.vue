<script setup lang="ts">
import { ref } from "vue";
import UserPicker from "@/components/UserPicker.vue";
import { useWebsocketService } from "@/composables/useWebsocketService";
import type { ShareTarget } from "@/lib/share-target";
import { useToastStore } from "@/stores/toast";
import type {
    ShareGroupToUsersMessage,
    ShareGroupToUsersResponse,
    ShareToUsersMessage,
    ShareToUsersResponse,
} from "@/types/messages";
import type { PickUserRecord } from "@/types/records";

// Every change is saved
// at once.
const props = defineProps<{
    target: ShareTarget;
    initialUsers: PickUserRecord[];
}>();
const emit = defineEmits<{ usersChanged: [users: PickUserRecord[]] }>();

const { sendMessage } = useWebsocketService();
const users = ref<PickUserRecord[]>([...props.initialUsers]);

const send = (userIds: number[]) =>
    props.target.kind === "note"
        ? sendMessage<ShareToUsersMessage, ShareToUsersResponse>(
              "notes",
              "shareToUsers",
              {
                  data: { note_id: props.target.id, user_ids: userIds },
                  expect: "shareToUsersResponse",
              },
          )
        : sendMessage<ShareGroupToUsersMessage, ShareGroupToUsersResponse>(
              "groups",
              "shareGroupToUsers",
              {
                  data: { group_id: props.target.id, user_ids: userIds },
                  expect: "shareGroupToUsersResponse",
              },
          );

const save = async (newUsers: PickUserRecord[]) => {
    const previous = users.value;
    users.value = newUsers;
    try {
        await send(newUsers.map((user) => user.id));
    } catch (error) {
        users.value = previous;
        useToastStore().reportError(error);
        return;
    }
    emit("usersChanged", newUsers);
};
</script>

<template>
    <UserPicker
        :selected="users"
        :selected-users-text="`${target.kind === 'note' ? 'Note' : 'Group'} is shared to:`"
        no-selected-users-text="No users."
        @select-user="(user) => save([...users, user])"
        @unselect-user="(user) => save(users.filter((u) => u.id !== user.id))"
    />
</template>
