import type { Message } from "./base";
import type {
    GroupRecord,
    GroupShareData,
    PublicGroupShareRecord,
    SharedGroupRecord,
    TreeRecord,
} from "../records";
import type { AddGroupRequest, UpdateGroupRequest } from "@/schemas/groups";

type GroupMessage<Type extends string, Data = unknown> = Message<
    "groups",
    Type,
    Data
>;

export type CreateGroupMessage = GroupMessage<
    "createGroup",
    { data: AddGroupRequest }
>;
export type CreateGroupResponse = GroupMessage<
    "createGroupResponse",
    { record: GroupRecord }
>;

export type UpdateGroupMessage = GroupMessage<
    "updateGroup",
    { id: number; data: UpdateGroupRequest }
>;
export type UpdateGroupResponse = GroupMessage<
    "updateGroupResponse",
    { updated_id: number; updated_data: UpdateGroupRequest }
>;

export type DeleteGroupMessage = GroupMessage<"deleteGroup", { id: number }>;
export type DeleteGroupResponse = GroupMessage<
    "deleteGroupResponse",
    { deleted_id: number }
>;
export type DeleteGroupProgress = GroupMessage<
    "deleteGroupProgress",
    { deleted_id: number; deleted_count: number }
>;

export type GetSingleGroupMessage = GroupMessage<
    "getSingleGroup",
    { id: number }
>;
export type GetSingleGroupResponse = GroupMessage<
    "getSingleGroupResponse",
    { record: GroupRecord | null }
>;

export type GetGroupShareDataMessage = GroupMessage<
    "getGroupShareData",
    { group_id: number }
>;
export type GetGroupShareDataResponse = GroupMessage<
    "getGroupShareDataResponse",
    GroupShareData
>;

export type ShareGroupToUsersMessage = GroupMessage<
    "shareGroupToUsers",
    { group_id: number; user_ids: number[] }
>;
export type ShareGroupToUsersResponse =
    GroupMessage<"shareGroupToUsersResponse">;

export type CreateGroupPublicShareMessage = GroupMessage<
    "createGroupPublicShare",
    { group_id: number; expires_at: number | null }
>;
export type CreateGroupPublicShareResponse = GroupMessage<
    "createGroupPublicShareResponse",
    { record: PublicGroupShareRecord }
>;

export type RemoveGroupPublicShareMessage = GroupMessage<
    "removeGroupPublicShare",
    { group_id: number; id: number }
>;
export type RemoveGroupPublicShareResponse = GroupMessage<
    "removeGroupPublicShareResponse",
    { removed_id: number }
>;

export type FindSharedGroupsMessage = GroupMessage<"findSharedGroups">;
export type FindSharedGroupsResponse = GroupMessage<
    "findSharedGroupsResponse",
    { records: SharedGroupRecord[] }
>;

export type GetSharedGroupTreeMessage = GroupMessage<
    "getSharedGroupTree",
    { group_id: number }
>;
export type GetSharedGroupTreeResponse = GroupMessage<
    "getSharedGroupTreeResponse",
    { group_id: number; records: TreeRecord[] }
>;

export type SetGroupFilesPublicMessage = GroupMessage<
    "setGroupFilesPublic",
    { group_id: number; is_public: boolean }
>;
export type SetGroupFilesPublicResponse = GroupMessage<
    "setGroupFilesPublicResponse",
    { job_id: string }
>;
export type GroupFilesPublicFinished = GroupMessage<
    "groupFilesPublicFinished",
    { group_id: number; is_public: boolean; note_count: number }
>;
export type GroupFilesPublicFailed = GroupMessage<
    "groupFilesPublicFailed",
    { group_id: number; message: string }
>;

export type GroupFrontendMessage =
    | CreateGroupMessage
    | UpdateGroupMessage
    | DeleteGroupMessage
    | GetSingleGroupMessage
    | GetGroupShareDataMessage
    | ShareGroupToUsersMessage
    | CreateGroupPublicShareMessage
    | RemoveGroupPublicShareMessage
    | FindSharedGroupsMessage
    | GetSharedGroupTreeMessage
    | SetGroupFilesPublicMessage;

export type GroupFrontendResponse =
    | CreateGroupResponse
    | UpdateGroupResponse
    | DeleteGroupResponse
    | DeleteGroupProgress
    | GetSingleGroupResponse
    | GetGroupShareDataResponse
    | ShareGroupToUsersResponse
    | CreateGroupPublicShareResponse
    | RemoveGroupPublicShareResponse
    | FindSharedGroupsResponse
    | GetSharedGroupTreeResponse
    | SetGroupFilesPublicResponse
    | GroupFilesPublicFinished
    | GroupFilesPublicFailed;
