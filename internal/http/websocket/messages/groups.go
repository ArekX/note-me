package messages

const (
	GroupsCreate    = "createGroup"
	GroupsUpdate    = "updateGroup"
	GroupsDelete    = "deleteGroup"
	GroupsGetSingle = "getSingleGroup"

	GroupsCreateResponse    = "createGroupResponse"
	GroupsUpdateResponse    = "updateGroupResponse"
	GroupsDeleteResponse    = "deleteGroupResponse"
	GroupsDeleteProgress    = "deleteGroupProgress"
	GroupsGetSingleResponse = "getSingleGroupResponse"
)

type CreateGroup struct {
	Header
	Data AddGroupRequest `json:"data"`
}

type CreateGroupResponse struct {
	Header
	Record GroupRecord `json:"record"`
}

type UpdateGroup struct {
	Header
	ID   int64              `json:"id"`
	Data UpdateGroupRequest `json:"data"`
}

type UpdateGroupResponse struct {
	Header
	UpdatedID   int64              `json:"updated_id"`
	UpdatedData UpdateGroupRequest `json:"updated_data"`
}

type DeleteGroup struct {
	Header
	ID int64 `json:"id"`
}

type DeleteGroupResponse struct {
	Header
	DeletedID int64 `json:"deleted_id"`
}

type DeleteGroupProgress struct {
	Header
	DeletedID    int64 `json:"deleted_id"`
	DeletedCount int   `json:"deleted_count"`
}

type GetSingleGroup struct {
	Header
	ID int64 `json:"id"`
}

type GetSingleGroupResponse struct {
	Header
	Record *GroupRecord `json:"record"`
}

const (
	GroupsGetShareData      = "getGroupShareData"
	GroupsShareToUsers      = "shareGroupToUsers"
	GroupsCreatePublicShare = "createGroupPublicShare"
	GroupsRemovePublicShare = "removeGroupPublicShare"
	GroupsFindShared        = "findSharedGroups"
	GroupsGetSharedTree     = "getSharedGroupTree"
	GroupsSetFilesPublic    = "setGroupFilesPublic"

	GroupsGetShareDataResponse      = "getGroupShareDataResponse"
	GroupsShareToUsersResponse      = "shareGroupToUsersResponse"
	GroupsCreatePublicShareResponse = "createGroupPublicShareResponse"
	GroupsRemovePublicShareResponse = "removeGroupPublicShareResponse"
	GroupsFindSharedResponse        = "findSharedGroupsResponse"
	GroupsGetSharedTreeResponse     = "getSharedGroupTreeResponse"
	GroupsSetFilesPublicResponse    = "setGroupFilesPublicResponse"
	GroupsFilesPublicFinished       = "groupFilesPublicFinished"
	GroupsFilesPublicFailed         = "groupFilesPublicFailed"

	GroupsNotifyFilesPublicFinished = "notifyGroupFilesPublicFinished" // backend
	GroupsNotifyFilesPublicFailed   = "notifyGroupFilesPublicFailed"   // backend
)

type GetGroupShareData struct {
	Header
	GroupID int64 `json:"group_id"`
}

type GetGroupShareDataResponse struct {
	Header
	Users []PickUserRecord         `json:"users"`
	Links []PublicGroupShareRecord `json:"links"`
}

type ShareGroupToUsers struct {
	Header
	GroupID int64   `json:"group_id"`
	UserIDs []int64 `json:"user_ids"`
}

type ShareGroupToUsersResponse struct{ Header }

type CreateGroupPublicShare struct {
	Header
	GroupID   int64  `json:"group_id"`
	ExpiresAt *int64 `json:"expires_at"`
}

type CreateGroupPublicShareResponse struct {
	Header
	Record PublicGroupShareRecord `json:"record"`
}

type RemoveGroupPublicShare struct {
	Header
	GroupID int64 `json:"group_id"`
	ID      int64 `json:"id"`
}

type RemoveGroupPublicShareResponse struct {
	Header
	RemovedID int64 `json:"removed_id"`
}

type FindSharedGroups struct{ Header }

type FindSharedGroupsResponse struct {
	Header
	Records []SharedGroupRecord `json:"records"`
}

type GetSharedGroupTree struct {
	Header
	GroupID int64 `json:"group_id"`
}

type GetSharedGroupTreeResponse struct {
	Header
	GroupID int64        `json:"group_id"`
	Records []TreeRecord `json:"records"`
}

type SetGroupFilesPublic struct {
	Header
	GroupID  int64 `json:"group_id"`
	IsPublic bool  `json:"is_public"`
}

type SetGroupFilesPublicResponse struct {
	Header
	JobID string `json:"job_id"`
}

type GroupFilesPublicFinished struct {
	Header
	GroupID   int64 `json:"group_id"`
	IsPublic  bool  `json:"is_public"`
	NoteCount int   `json:"note_count"`
}

type GroupFilesPublicFailed struct {
	Header
	GroupID int64  `json:"group_id"`
	Message string `json:"message"`
}

type NotifyGroupFilesPublicFinished struct {
	Header
	UserID    int64 `json:"user_id"`
	GroupID   int64 `json:"group_id"`
	IsPublic  bool  `json:"is_public"`
	NoteCount int   `json:"note_count"`
}

type NotifyGroupFilesPublicFailed struct {
	Header
	UserID  int64  `json:"user_id"`
	GroupID int64  `json:"group_id"`
	Message string `json:"message"`
}
