package sqlrepo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"noteme/internal/components/repository"
)

// Pairs of a user and a note they read through a shared group. With
// visibleOnly false, deleted notes and groups stay in, so recipients of a
// note that was just deleted can still be told about it.
func groupNoteAccess(visibleOnly bool) string {
	groupVisible, childVisible, noteVisible := "", "", ""
	if visibleOnly {
		groupVisible = ` WHERE "sg"."is_deleted" = false`
		childVisible = ` WHERE "cg"."is_deleted" = false`
		noteVisible = ` AND "fn"."is_deleted" = false`
	}
	// UNION (not UNION ALL) stops the walk if the stored parents ever form a cycle.
	return `(WITH RECURSIVE "shared_group"("user_id", "id") AS (
		SELECT "gsu"."user_id", "gsu"."group_id" FROM "group_share_user" "gsu"
		INNER JOIN "group" "sg" ON "sg"."id" = "gsu"."group_id"` + groupVisible + `
		UNION
		SELECT "s"."user_id", "cg"."id" FROM "group" "cg"
		INNER JOIN "shared_group" "s" ON "cg"."parent_id" = "s"."id"` + childVisible + `
	)
	SELECT "s"."user_id", "gn"."note_id" FROM "shared_group" "s"
	INNER JOIN "group_note" "gn" ON "gn"."group_id" = "s"."id"
	INNER JOIN "note" "fn" ON "fn"."id" = "gn"."note_id" AND "fn"."user_id" = "gn"."user_id"
	WHERE "fn"."is_encrypted" = false` + noteVisible + `)`
}

// The ids of the notes the user given as the single argument reads through
// shared groups.
func groupSharedNoteIds() string {
	return `SELECT "note_id" FROM ` + groupNoteAccess(true) + ` "access" WHERE "access"."user_id" = ?`
}

// The group and the groups above it, up to the first deleted one.
const groupAncestors = `WITH RECURSIVE "ancestor"("id", "parent_id") AS (
	SELECT "id", "parent_id" FROM "group" WHERE "id" = ? AND "is_deleted" = false
	UNION
	SELECT "g"."id", "g"."parent_id" FROM "group" "g" INNER JOIN "ancestor" "a" ON "g"."id" = "a"."parent_id"
	WHERE "g"."is_deleted" = false
)`

func (r *Repository) GetGroupShareData(ctx context.Context, groupId int64) (*repository.GroupShareData, error) {
	data := &repository.GroupShareData{Users: []repository.PickUserRecord{}, Links: []repository.PublicGroupShareRecord{}}

	users, err := r.q.QueryContext(
		ctx,
		`SELECT "user"."id", "user"."name", "user"."username" FROM "group_share_user"
		 INNER JOIN "user" ON "user"."id" = "group_share_user"."user_id"
		 WHERE "group_share_user"."group_id" = ?
		 ORDER BY "group_share_user"."id"`,
		groupId,
	)
	if err != nil {
		return nil, fmt.Errorf("get group share users: %w", err)
	}
	defer users.Close()
	for users.Next() {
		var user repository.PickUserRecord
		if err := users.Scan(&user.Id, &user.Name, &user.Username); err != nil {
			return nil, fmt.Errorf("scan group share user: %w", err)
		}
		data.Users = append(data.Users, user)
	}
	if err := users.Err(); err != nil {
		return nil, fmt.Errorf("read group share users: %w", err)
	}
	users.Close()

	links, err := r.q.QueryContext(
		ctx,
		`SELECT "id", "group_id", "identifier", "created_at", "expires_at" FROM "group_share_link"
		 WHERE "group_id" = ? ORDER BY "created_at" DESC, "id" DESC`,
		groupId,
	)
	if err != nil {
		return nil, fmt.Errorf("get group share links: %w", err)
	}
	defer links.Close()
	for links.Next() {
		var link repository.PublicGroupShareRecord
		if err := links.Scan(&link.Id, &link.GroupId, &link.Identifier, &link.CreatedAt, &link.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scan group share link: %w", err)
		}
		data.Links = append(data.Links, link)
	}
	if err := links.Err(); err != nil {
		return nil, fmt.Errorf("read group share links: %w", err)
	}

	return data, nil
}

// Ids of missing users and of the owner are ignored. A removed user loses the
// reminders and notifications of the notes they can no longer read and the
// notification about the share.
func (r *Repository) SetGroupUserShare(ctx context.Context, ownerId int, groupId int64, userIds []int64) ([]int64, []int, error) {
	added := []int64{}
	removed := []int{}
	err := r.runInTransaction(ctx, func(tx *Repository) error {
		existing, err := queryIds(ctx, tx.q, `SELECT "user_id" FROM "group_share_user" WHERE "group_id" = ?`, groupId)
		if err != nil {
			return err
		}

		wanted := []int64{}
		if len(userIds) > 0 {
			args := []any{ownerId}
			for _, id := range userIds {
				args = append(args, id)
			}
			wanted, err = queryIds(ctx, tx.q,
				`SELECT "id" FROM "user" WHERE "id" != ? AND "id" IN (`+placeholders(len(userIds))+`) ORDER BY "id"`,
				args...)
			if err != nil {
				return err
			}
		}

		for _, id := range wanted {
			if slices.Contains(existing, id) {
				continue
			}
			created, err := tx.insertIfAbsent(ctx,
				`INSERT INTO "group_share_user" ("group_id", "user_id", "created_at") VALUES (?, ?, ?)`,
				[]string{"group_id", "user_id"}, groupId, id, now())
			if err != nil {
				return err
			}
			if created {
				added = append(added, id)
			}
		}
		for _, id := range existing {
			if slices.Contains(wanted, id) {
				continue
			}
			if _, err := tx.q.ExecContext(ctx, `DELETE FROM "group_share_user" WHERE "group_id" = ? AND "user_id" = ?`, groupId, id); err != nil {
				return err
			}
			if err := tx.removeGroupSharedNotifications(ctx, int(id), groupId); err != nil {
				return err
			}
			removed = append(removed, int(id))
		}
		return tx.removeLostNoteAccess(ctx, removed)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("set group user share: %w", err)
	}
	return added, removed, nil
}

// The payload keeps the group id under group_id, so the note id lookups on
// notifications never match it.
func (r *Repository) removeGroupSharedNotifications(ctx context.Context, userId int, groupId int64) error {
	rows, err := r.q.QueryContext(ctx, `SELECT "id", "data" FROM "notification" WHERE "user_id" = ?`, userId)
	if err != nil {
		return err
	}
	defer rows.Close()

	ids := []any{}
	for rows.Next() {
		var id int64
		var data string
		if err := rows.Scan(&id, &data); err != nil {
			return err
		}
		var notification struct {
			Type    string `json:"type"`
			Payload struct {
				GroupId int64 `json:"group_id"`
			} `json:"payload"`
		}
		if json.Unmarshal([]byte(data), &notification) == nil && notification.Type == "group-shared" && notification.Payload.GroupId == groupId {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	if len(ids) == 0 {
		return nil
	}
	_, err = r.q.ExecContext(ctx, `DELETE FROM "notification" WHERE "id" IN (`+placeholders(len(ids))+`)`, ids...)
	return err
}

func (r *Repository) CreateGroupPublicShare(ctx context.Context, groupId int64, expiresAt *int64) (*repository.PublicGroupShareRecord, error) {
	record := &repository.PublicGroupShareRecord{GroupId: groupId, Identifier: uuid.NewString(), CreatedAt: now(), ExpiresAt: expiresAt}
	var err error
	record.Id, err = r.insert(
		ctx,
		`INSERT INTO "group_share_link" ("identifier", "group_id", "created_at", "expires_at") VALUES (?, ?, ?, ?)`,
		record.Identifier, groupId, record.CreatedAt, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create group public share: %w", err)
	}
	return record, nil
}

func (r *Repository) RemoveGroupPublicShare(ctx context.Context, groupId int64, id int64) error {
	if _, err := r.q.ExecContext(ctx, `DELETE FROM "group_share_link" WHERE "id" = ? AND "group_id" = ?`, id, groupId); err != nil {
		return fmt.Errorf("remove group public share: %w", err)
	}
	return nil
}

func (r *Repository) RemoveExpiredGroupPublicShares(ctx context.Context) ([]repository.ExpiredPublicGroupShare, error) {
	expired := []repository.ExpiredPublicGroupShare{}
	err := r.runInTransaction(ctx, func(tx *Repository) error {
		before := now()
		rows, err := tx.q.QueryContext(ctx,
			`SELECT DISTINCT "group"."id", "group"."user_id" FROM "group_share_link"
			 INNER JOIN "group" ON "group"."id" = "group_share_link"."group_id"
			 WHERE "group_share_link"."expires_at" < ?
			 ORDER BY "group"."id"`,
			before)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var share repository.ExpiredPublicGroupShare
			if err := rows.Scan(&share.GroupId, &share.OwnerId); err != nil {
				return err
			}
			expired = append(expired, share)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()

		_, err = tx.q.ExecContext(ctx, `DELETE FROM "group_share_link" WHERE "expires_at" < ?`, before)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("remove expired group public shares: %w", err)
	}
	return expired, nil
}

func (r *Repository) FindUserSharedGroups(ctx context.Context, userId int) ([]repository.SharedGroupRecord, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT "group"."id", "group_share_user"."id", "group"."name", "user"."name", "group_share_user"."created_at"
		 FROM "group_share_user"
		 INNER JOIN "group" ON "group"."id" = "group_share_user"."group_id"
		 INNER JOIN "user" ON "user"."id" = "group"."user_id"
		 WHERE "group_share_user"."user_id" = ? AND "group"."is_deleted" = false
		 ORDER BY "group_share_user"."created_at" DESC, "group_share_user"."id" DESC`,
		userId,
	)
	if err != nil {
		return nil, fmt.Errorf("find shared groups: %w", err)
	}
	defer rows.Close()

	records := []repository.SharedGroupRecord{}
	for rows.Next() {
		var record repository.SharedGroupRecord
		if err := rows.Scan(&record.Id, &record.ShareId, &record.Name, &record.UserName, &record.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan shared group: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read shared groups: %w", err)
	}
	return records, nil
}

func (r *Repository) UserCanReadGroup(ctx context.Context, userId int, groupId int64) (bool, error) {
	var found bool
	err := r.q.QueryRowContext(
		ctx,
		groupAncestors+`
		SELECT EXISTS (
			SELECT 1 FROM "group_share_user"
			WHERE "user_id" = ? AND "group_id" IN (SELECT "id" FROM "ancestor")
		)`,
		groupId, userId,
	).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check shared group: %w", err)
	}
	return found, nil
}

func (r *Repository) FindGroupShareUserIds(ctx context.Context, groupId int64) ([]int, error) {
	ids, err := queryIds(ctx, r.q,
		`WITH RECURSIVE "ancestor"("id", "parent_id") AS (
			SELECT "id", "parent_id" FROM "group" WHERE "id" = ?
			UNION
			SELECT "g"."id", "g"."parent_id" FROM "group" "g" INNER JOIN "ancestor" "a" ON "g"."id" = "a"."parent_id"
		)
		SELECT DISTINCT "user_id" FROM "group_share_user"
		WHERE "group_id" IN (SELECT "id" FROM "ancestor")
		ORDER BY "user_id"`,
		groupId)
	if err != nil {
		return nil, fmt.Errorf("find group share users: %w", err)
	}
	userIds := make([]int, 0, len(ids))
	for _, id := range ids {
		userIds = append(userIds, int(id))
	}
	return userIds, nil
}

func (r *Repository) GetSharedTreeList(ctx context.Context, groupId int64) ([]repository.TreeRecord, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT 'group' AS "type", "id", "name", 0 AS "is_encrypted",
			COALESCE((
				SELECT 1 FROM "group" "gc" WHERE "gc"."parent_id" = "group"."id" AND "gc"."is_deleted" = false
				UNION
				SELECT 1 FROM "group_note" "gn" INNER JOIN "note" "n" ON "n"."id" = "gn"."note_id" AND "n"."user_id" = "gn"."user_id"
				WHERE "gn"."group_id" = "group"."id" AND "n"."is_deleted" = false AND "n"."is_encrypted" = false
				LIMIT 1
			), 0) AS "has_children"
		 FROM "group"
		 WHERE "parent_id" = ? AND "is_deleted" = false
		 UNION ALL
		 SELECT 'note' AS "type", "note"."id" AS "id", "note"."title" AS "name", 0 AS "is_encrypted", 0 AS "has_children"
		 FROM "group_note"
		 INNER JOIN "note" ON "note"."id" = "group_note"."note_id" AND "note"."user_id" = "group_note"."user_id"
		 WHERE "group_note"."group_id" = ? AND "note"."is_deleted" = false AND "note"."is_encrypted" = false
		 ORDER BY "type", "id"`,
		groupId, groupId,
	)
	if err != nil {
		return nil, fmt.Errorf("get shared tree list: %w", err)
	}
	defer rows.Close()

	records := []repository.TreeRecord{}
	for rows.Next() {
		var record repository.TreeRecord
		if err := rows.Scan(&record.Type, &record.Id, &record.Name, &record.IsEncrypted, &record.HasChildren); err != nil {
			return nil, fmt.Errorf("scan shared tree list: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read shared tree list: %w", err)
	}
	return records, nil
}

func (r *Repository) GetPublicShareGroup(ctx context.Context, identifier string) (*repository.PublicGroupRecord, error) {
	var record repository.PublicGroupRecord
	err := r.q.QueryRowContext(
		ctx,
		`SELECT "group"."id", "group"."name", "user"."name" FROM "group_share_link"
		 INNER JOIN "group" ON "group"."id" = "group_share_link"."group_id"
		 INNER JOIN "user" ON "user"."id" = "group"."user_id"
		 WHERE "group_share_link"."identifier" = ? AND "group"."is_deleted" = false
		   AND ("group_share_link"."expires_at" IS NULL OR "group_share_link"."expires_at" > ?)`,
		identifier, now(),
	).Scan(&record.Id, &record.Name, &record.UserName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get public share group: %w", err)
	}
	return &record, nil
}

func (r *Repository) PublicShareHasGroup(ctx context.Context, identifier string, groupId int64) (bool, error) {
	var found bool
	err := r.q.QueryRowContext(
		ctx,
		groupAncestors+`
		SELECT EXISTS (
			SELECT 1 FROM "group_share_link"
			WHERE "identifier" = ? AND "group_id" IN (SELECT "id" FROM "ancestor")
			  AND ("expires_at" IS NULL OR "expires_at" > ?)
		)`,
		groupId, identifier, now(),
	).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check public share group: %w", err)
	}
	return found, nil
}

func (r *Repository) GetPublicShareGroupNote(ctx context.Context, identifier string, noteId int64) (*repository.SharedNoteRecord, error) {
	var groupId sql.NullInt64
	err := r.q.QueryRowContext(
		ctx,
		`SELECT "group_note"."group_id" FROM "group_note"
		 INNER JOIN "note" ON "note"."id" = "group_note"."note_id" AND "note"."user_id" = "group_note"."user_id"
		 WHERE "note"."id" = ? AND "note"."is_deleted" = false AND "note"."is_encrypted" = false`,
		noteId,
	).Scan(&groupId)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !groupId.Valid) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get public share group note: %w", err)
	}

	inShare, err := r.PublicShareHasGroup(ctx, identifier, groupId.Int64)
	if err != nil || !inShare {
		return nil, err
	}

	record, err := scanSharedNote(r.q.QueryRowContext(
		ctx,
		`SELECT `+r.sharedNoteColumns()+`
		 FROM "note"
		 INNER JOIN "user" ON "user"."id" = "note"."user_id"
		 WHERE "note"."id" = ?`,
		noteId,
	))
	if err != nil {
		return nil, fmt.Errorf("get public share group note: %w", err)
	}
	return record, nil
}

func (r *Repository) FindGroupNoteTexts(ctx context.Context, userId int, groupId int64, fromId int64, limit int) ([]repository.GroupNoteText, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`WITH RECURSIVE "descendant"("id") AS (
			SELECT "id" FROM "group" WHERE "id" = ? AND "user_id" = ? AND "is_deleted" = false
			UNION
			SELECT "g"."id" FROM "group" "g" INNER JOIN "descendant" "d" ON "g"."parent_id" = "d"."id"
			WHERE "g"."is_deleted" = false
		)
		SELECT "note"."id", "note"."note" FROM "group_note"
		INNER JOIN "note" ON "note"."id" = "group_note"."note_id"
		WHERE "group_note"."group_id" IN (SELECT "id" FROM "descendant") AND "group_note"."user_id" = ?
		  AND "note"."user_id" = ? AND "note"."is_deleted" = false AND "note"."is_encrypted" = false
		  AND "note"."id" > ?
		ORDER BY "note"."id"
		LIMIT ?`,
		groupId, userId, userId, userId, fromId, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("find group note texts: %w", err)
	}
	defer rows.Close()

	records := []repository.GroupNoteText{}
	for rows.Next() {
		var record repository.GroupNoteText
		if err := rows.Scan(&record.Id, &record.Note); err != nil {
			return nil, fmt.Errorf("scan group note text: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read group note texts: %w", err)
	}
	return records, nil
}

func (r *Repository) RemoveLostNoteAccess(ctx context.Context, userIds []int) error {
	err := r.runInTransaction(ctx, func(tx *Repository) error {
		return tx.removeLostNoteAccess(ctx, userIds)
	})
	if err != nil {
		return fmt.Errorf("remove lost note access: %w", err)
	}
	return nil
}

// Notes in the recycle bin still count as readable, so restoring one brings
// its reminders back with it.
func (r *Repository) removeLostNoteAccess(ctx context.Context, userIds []int) error {
	for _, userId := range userIds {
		candidates, err := queryIds(ctx, r.q,
			`SELECT "note_id" FROM "note_reminder" WHERE "user_id" = ?
			 UNION
			 SELECT `+r.dialect.notificationNoteId+` FROM "notification"
			 WHERE "user_id" = ? AND `+r.dialect.notificationNoteId+` IS NOT NULL`,
			userId, userId)
		if err != nil {
			return err
		}
		if len(candidates) == 0 {
			continue
		}

		args := []any{}
		for _, id := range candidates {
			args = append(args, id)
		}
		readable, err := queryIds(ctx, r.q,
			`SELECT "note"."id" FROM "note"
			 WHERE "note"."id" IN (`+placeholders(len(candidates))+`) AND (
				"note"."user_id" = ?
				OR "note"."id" IN (SELECT "note_id" FROM "note_share_user" WHERE "user_id" = ?)
				OR "note"."id" IN (SELECT "note_id" FROM `+groupNoteAccess(false)+` "access" WHERE "access"."user_id" = ?)
			 )`,
			append(args, userId, userId, userId)...)
		if err != nil {
			return err
		}

		lost := []any{userId}
		for _, id := range candidates {
			if !slices.Contains(readable, id) {
				lost = append(lost, id)
			}
		}
		if len(lost) == 1 {
			continue
		}
		for _, statement := range []string{
			`DELETE FROM "note_reminder" WHERE "user_id" = ? AND "note_id" IN (` + placeholders(len(lost)-1) + `)`,
			`DELETE FROM "notification" WHERE "user_id" = ? AND ` + r.dialect.notificationNoteId + ` IN (` + placeholders(len(lost)-1) + `)`,
		} {
			if _, err := r.q.ExecContext(ctx, statement, lost...); err != nil {
				return err
			}
		}
	}
	return nil
}
