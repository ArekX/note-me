<script setup lang="ts">
import Button from "@/components/Button.vue";
import Loader from "@/components/Loader.vue";
import { useGroupFilesStore } from "@/stores/group-files";

const props = defineProps<{ groupId: number }>();

const groupFiles = useGroupFilesStore();
</script>

<template>
    <div>
        <p class="mb-2">
            Files you uploaded are private, so the people you share this group
            with cannot open the ones linked in its notes. Make them public to
            let anyone with a file's link open it.
        </p>
        <p class="mb-4 text-muted text-sm">
            This goes through every note in this group and its subgroups, except
            protected notes, and runs in the background. Files linked in notes
            added or changed later stay as they are until you run it again.
        </p>
        <Loader v-if="groupFiles.isRunning(props.groupId)" color="white">
            Changing files...
        </Loader>
        <div v-else class="flex flex-wrap gap-2">
            <Button
                color="success"
                @click="groupFiles.start(props.groupId, true)"
            >
                Make files public
            </Button>
            <Button @click="groupFiles.start(props.groupId, false)">
                Make files private
            </Button>
        </div>
    </div>
</template>
