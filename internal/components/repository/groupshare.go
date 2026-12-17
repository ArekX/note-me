package repository

import "context"

type PublicGroupShareRecord struct {
	Id         int64
	GroupId    int64
	Identifier string
	CreatedAt  int64
	ExpiresAt  *int64
}

type GroupShareData struct {
	Users []PickUserRecord
	Links []PublicGroupShareRecord
}

type SharedGroupRecord struct {
	Id        int64
	ShareId   int64
	Name      string
	UserName  string
	CreatedAt int64
}

type PublicGroupRecord struct {
	Id       int64
	Name     string
	UserName string
}

type ExpiredPublicGroupShare struct {
	GroupId int64
	OwnerId int
}

type GroupNoteText struct {
	Id   int64
	Note string
}

// A shared group gives read access to every note in it and in the groups
// below it, including ones added later; protected notes are never included.
type GroupShares interface {
	GetGroupShareData(ctx context.Context, groupId int64) (*GroupShareData, error)
	// Returns the users that were added and the ones that were removed.
	SetGroupUserShare(ctx context.Context, ownerId int, groupId int64, userIds []int64) (added []int64, removed []int, err error)
	CreateGroupPublicShare(ctx context.Context, groupId int64, expiresAt *int64) (*PublicGroupShareRecord, error)
	RemoveGroupPublicShare(ctx context.Context, groupId int64, id int64) error
	RemoveExpiredGroupPublicShares(ctx context.Context) ([]ExpiredPublicGroupShare, error)
	FindUserSharedGroups(ctx context.Context, userId int) ([]SharedGroupRecord, error)
	UserCanReadGroup(ctx context.Context, userId int, groupId int64) (bool, error)
	// Users who read the group through a share of it or of a group above it.
	FindGroupShareUserIds(ctx context.Context, groupId int64) ([]int, error)
	GetSharedTreeList(ctx context.Context, groupId int64) ([]TreeRecord, error)
	GetPublicShareGroup(ctx context.Context, identifier string) (*PublicGroupRecord, error)
	PublicShareHasGroup(ctx context.Context, identifier string, groupId int64) (bool, error)
	GetPublicShareGroupNote(ctx context.Context, identifier string, noteId int64) (*SharedNoteRecord, error)
	// The owner's unprotected notes in the group and below it, by id after fromId.
	FindGroupNoteTexts(ctx context.Context, userId int, groupId int64, fromId int64, limit int) ([]GroupNoteText, error)
	// Deletes the reminders and note notifications of these users for notes
	// they can no longer read.
	RemoveLostNoteAccess(ctx context.Context, userIds []int) error
}
