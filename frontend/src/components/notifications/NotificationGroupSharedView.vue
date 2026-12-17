<script setup lang="ts">
import Button from "@/components/Button.vue";
import { closeAllPopovers } from "@/composables/useSinglePopover";
import { useSharedGroup } from "@/composables/useSharedGroup";
import { useSidebar } from "@/composables/useSidebar";
import type { GroupSharedData } from "@/types/records";

const props = defineProps<{ data: GroupSharedData }>();

const sharedGroup = useSharedGroup();
const sidebar = useSidebar();

const openGroup = () => {
    sharedGroup.enter({
        id: props.data.group_id,
        name: props.data.name,
        user_name: props.data.user_name,
    });
    sidebar.show("shared");
    closeAllPopovers();
};
</script>

<template>
    <div class="p-4 rounded-md">
        <h3 class="text-sm font-bold mb-2">
            Group "{{ data.name }}" has been shared with you by
            {{ data.user_name }}.
        </h3>
        <div>
            <Button color="success" size="xs" @click="openGroup">View</Button>
        </div>
    </div>
</template>
