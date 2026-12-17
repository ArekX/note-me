<script setup lang="ts">
import HelpLink from "../HelpLink.vue";
</script>

<template>
    <div>
        <h1>Sharing notes</h1>

        <p>
            Notes can be shared between users or they can be shared with anyone
            outside of NoteMe. To share a note, click on Share menu either on
            the note in the menu in the sidebar or on the top right menu of the
            note. Notes can only be shared to other people in read-only mode
            since they can only be edited by you.
        </p>

        <p>
            Sharing a note with users will send them a notification that you
            have shared a note with them. Sharing a note with everyone creates a
            custom link which will be shown to anyone who has that link. When
            creating a link you can also set the expiration date after which the
            link will no longer work. A note can have multiple share links so
            that you can create links with different expiration dates or no
            expiration date at all.
        </p>

        <p>
            If you share a protected note, that note cannot be opened by anyone
            you shared it to as it is protected by your password.
        </p>

        <p>
            Please note that sharing a note will not automatically share all
            note files. This is done for security reasons as files can contain
            sensitive information. If you want to share files as well you will
            need to make them public. You can either do this by visiting
            <HelpLink :to="{ name: 'profile-files' }">
                files in your profile</HelpLink
            >
            or by using the Files feature in the upper right menu of the note.
            Files feature shows you which files are added to the note and allows
            you to make them all public or private.
        </p>

        <h2>Sharing groups</h2>

        <p>
            A whole group can be shared the same way: pick Share in the menu of
            the group in the sidebar. Everyone you share a group with can read
            every note in it and in all of its subgroups, including notes you
            add later. A note moved out of the group is no longer shared, and
            protected notes in the group are never shown to anyone but you.
        </p>

        <p>
            Groups shared with you appear at the top of Shared with me. Opening
            one shows that group in the sidebar, where you can open its
            subgroups and read its notes. Use the exit button at the top of the
            sidebar to go back to Shared with me. A public link of a group shows
            the same group to anyone with the link, with the group on the left
            side and the note you open on the right.
        </p>

        <p>
            The Files tab of the group share window makes the files linked in
            the notes of the group and its subgroups public or private in one
            go. It runs in the background and only changes the files that are
            linked at that moment, so run it again after adding files to the
            notes of the group.
        </p>
    </div>
</template>
