import type {
    PublicGroupShareRecord,
    PublicNoteShareRecord,
} from "@/types/records";

export interface ShareTarget {
    kind: "note" | "group";
    id: number;
}

export type PublicShareLink = PublicNoteShareRecord | PublicGroupShareRecord;

export const publicLinkPath = (target: ShareTarget, identifier: string) =>
    target.kind === "note"
        ? `/public/${identifier}`
        : `/public/group/${identifier}`;
