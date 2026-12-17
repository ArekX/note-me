<script setup lang="ts">
import { ref } from "vue";
import Button from "@/components/Button.vue";
import Icon from "@/components/Icon.vue";
import TimeAgo from "@/components/TimeAgo.vue";
import CreateLinkForm from "./CreateLinkForm.vue";
import IconButton from "@/components/IconButton.vue";
import { useWebsocketService } from "@/composables/useWebsocketService";
import {
    publicLinkPath,
    type PublicShareLink,
    type ShareTarget,
} from "@/lib/share-target";
import { useToastStore } from "@/stores/toast";
import type {
    RemoveGroupPublicShareMessage,
    RemoveGroupPublicShareResponse,
    RemovePublicShareMessage,
    RemovePublicShareResponse,
} from "@/types/messages";

const props = defineProps<{
    target: ShareTarget;
    initialLinks: PublicShareLink[];
}>();
const emit = defineEmits<{ linksChanged: [links: PublicShareLink[]] }>();

const { sendMessage } = useWebsocketService();
const links = ref<PublicShareLink[]>([...props.initialLinks]);

const linkPath = (link: PublicShareLink) =>
    publicLinkPath(props.target, link.identifier);

const setLinks = (newLinks: PublicShareLink[]) => {
    links.value = newLinks;
    emit("linksChanged", newLinks);
};

const remove = (id: number) =>
    props.target.kind === "note"
        ? sendMessage<RemovePublicShareMessage, RemovePublicShareResponse>(
              "notes",
              "removePublicShare",
              {
                  data: { note_id: props.target.id, id },
                  expect: "removePublicShareResponse",
              },
          )
        : sendMessage<
              RemoveGroupPublicShareMessage,
              RemoveGroupPublicShareResponse
          >("groups", "removeGroupPublicShare", {
              data: { group_id: props.target.id, id },
              expect: "removeGroupPublicShareResponse",
          });

const deleteLink = async (link: PublicShareLink) => {
    try {
        await remove(link.id);
    } catch (error) {
        useToastStore().reportError(error);
        return;
    }
    setLinks(links.value.filter((l) => l.id !== link.id));
};

const copyLink = async (link: PublicShareLink) => {
    await navigator.clipboard.writeText(location.origin + linkPath(link));
    useToastStore().addMessage({
        type: "success",
        text: `Link "${link.identifier}" copied to clipboard`,
    });
};
</script>

<template>
    <div>
        <strong>Important:</strong> Links generated here can be viewed by anyone
        with that link.

        <div class="mt-4">
            <div class="text-xl font-semibold py-2">
                Public links for this {{ target.kind }}
            </div>
            <div
                v-for="link in links"
                :key="link.id"
                class="flex flex-wrap items-center justify-between p-2 border rounded-lg border-line bg-surface-2 mb-2"
            >
                <div class="max-md:basis-full max-md:max-w-full">
                    <a
                        :href="linkPath(link)"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="text-md font-semibold block mb-2 underline whitespace-nowrap overflow-hidden text-ellipsis"
                    >
                        Link: {{ link.identifier }}
                    </a>
                    <div class="text-sm">
                        <p>
                            Expires
                            <TimeAgo
                                :time="link.expires_at"
                                empty-text="- never"
                            />
                        </p>
                        <p>Created <TimeAgo :time="link.created_at" /></p>
                    </div>
                </div>
                <div class="max-md:flex max-md:basis-full max-md:pt-2">
                    <Button
                        color="success"
                        size="sm"
                        title="Copy link"
                        add-class="md:mr-2 max-md:block max-md:basis-1/2"
                        @click="copyLink(link)"
                    >
                        <Icon name="clipboard" />
                    </Button>
                    <IconButton
                        icon="trash"
                        title="Delete link"
                        add-class="max-md:ml-2 max-md:block max-md:basis-1/2"
                        danger
                        @click="deleteLink(link)"
                    />
                </div>
            </div>
            <div v-if="links.length === 0" class="text-muted">
                No public links created.
            </div>
        </div>

        <CreateLinkForm
            :target="target"
            @link-created="(link) => setLinks([link, ...links])"
        />
    </div>
</template>
