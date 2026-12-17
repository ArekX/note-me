import type { PickUserRecord, RecordId } from "./records";

export interface PublicNoteShareRecord extends RecordId {
    note_id: number;
    identifier: string;
    created_at: number;
    expires_at: number | null;
}

export interface PublicGroupShareRecord extends RecordId {
    group_id: number;
    identifier: string;
    created_at: number;
    expires_at: number | null;
}

export interface GroupShareData {
    users: PickUserRecord[];
    links: PublicGroupShareRecord[];
}

export interface SharedGroupRecord extends RecordId {
    share_id: number;
    name: string;
    user_name: string;
    created_at: number;
}

export interface PublicGroup extends RecordId {
    name: string;
    user_name: string;
}

export interface PublicSharedNote extends RecordId {
    title: string;
    note: string;
    is_encrypted: boolean;
    is_wide: boolean;
    tags: string[];
    updated_at: number;
    user_name: string;
}

export interface NoteShareData {
    users: PickUserRecord[];
    links: PublicNoteShareRecord[];
}

export interface UserSharedNoteMeta extends RecordId {
    share_id: number;
    title: string;
    is_encrypted: boolean;
    user_name: string;
    created_at: number;
}

export interface FindUserSharedNotesFilters {
    fromCreatedAt?: number;
    fromShareId?: number;
    limit?: number;
}
