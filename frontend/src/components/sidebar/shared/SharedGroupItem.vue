<script setup lang="ts">
import Icon from "@/components/Icon.vue";
import TimeAgo from "@/components/TimeAgo.vue";
import type { SharedGroupRecord } from "@/types/records";

defineProps<{ record: SharedGroupRecord }>();
</script>

<template>
    <div
        class="flex items-start gap-3 px-3 py-2.5 cursor-pointer hover:bg-surface-2"
    >
        <Icon name="folder" type="solid" class-name="shrink-0 text-muted" />
        <div class="grow min-w-0">
            <div class="truncate">{{ record.name }}</div>
            <div class="text-xs text-muted">
                <span class="block truncate">
                    <Icon name="share-alt" size="sm" /> by
                    {{ record.user_name }}
                </span>
                <span class="block truncate">
                    <Icon name="time-five" size="sm" />
                    <TimeAgo :time="record.created_at" />
                </span>
            </div>
        </div>
        <Icon name="chevron-right" class-name="shrink-0 text-muted" />
    </div>
</template>
