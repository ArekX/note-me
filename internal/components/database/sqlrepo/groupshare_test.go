package sqlrepo

import (
	"context"
	"slices"
	"testing"

	"noteme/internal/components/repository"
)

type groupShareFixture struct {
	owner, reader, other int
	top, child, outside  int64
	inTop, inChild       int64
	protected, deleted   int64
	outsideNote          int64
}

// top > child, both with notes; outside is another group of the owner.
func newGroupShareFixture(t *testing.T, r *Repository) groupShareFixture {
	t.Helper()
	ctx := context.Background()
	f := groupShareFixture{
		owner:  createTestUser(t, r, "owner"),
		reader: createTestUser(t, r, "reader"),
		other:  createTestUser(t, r, "other"),
	}
	f.top = createTestGroup(t, r, f.owner, "Top", nil)
	f.child = createTestGroup(t, r, f.owner, "Child", &f.top)
	f.outside = createTestGroup(t, r, f.owner, "Outside", nil)
	f.inTop = newTestNote(t, r, f.owner, "In top", &f.top)
	f.inChild = newTestNote(t, r, f.owner, "In child", &f.child)
	f.protected = newTestNote(t, r, f.owner, "Protected", &f.child)
	f.deleted = newTestNote(t, r, f.owner, "Deleted", &f.child)
	f.outsideNote = newTestNote(t, r, f.owner, "Outside note", &f.outside)

	encrypted := true
	if err := r.UpdateNote(ctx, f.owner, f.protected, repository.NoteUpdate{IsEncrypted: &encrypted}); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteNote(ctx, f.owner, f.deleted); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f groupShareFixture) share(t *testing.T, r *Repository, groupId int64, userIds ...int) {
	t.Helper()
	ids := []int64{}
	for _, id := range userIds {
		ids = append(ids, int64(id))
	}
	if _, _, err := r.SetGroupUserShare(context.Background(), f.owner, groupId, ids); err != nil {
		t.Fatal(err)
	}
}

func TestSetGroupUserShare(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)

	added, removed, err := r.SetGroupUserShare(ctx, f.owner, f.top, []int64{int64(f.reader), int64(f.owner), 999})
	if err != nil || !slices.Equal(added, []int64{int64(f.reader)}) || len(removed) != 0 {
		t.Fatalf("first share = %v, %v, %v", added, removed, err)
	}
	added, removed, err = r.SetGroupUserShare(ctx, f.owner, f.top, []int64{int64(f.other)})
	if err != nil || !slices.Equal(added, []int64{int64(f.other)}) || !slices.Equal(removed, []int{f.reader}) {
		t.Errorf("second share = %v, %v, %v", added, removed, err)
	}

	data, err := r.GetGroupShareData(ctx, f.top)
	if err != nil || len(data.Users) != 1 || data.Users[0].Id != int64(f.other) || len(data.Links) != 0 {
		t.Errorf("share data = %+v, %v", data, err)
	}
}

func TestGroupShareGivesReadAccess(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)
	f.share(t, r, f.top, f.reader)

	for _, note := range []int64{f.inTop, f.inChild} {
		if record, err := r.GetUserShareNote(ctx, f.reader, note); err != nil || record == nil {
			t.Errorf("GetUserShareNote(%d) = %v, %v", note, record, err)
		}
		if shared, err := r.SharedNoteWithUser(ctx, f.reader, note); err != nil || !shared {
			t.Errorf("SharedNoteWithUser(%d) = %v, %v", note, shared, err)
		}
		if record, err := r.GetNoteDetails(ctx, f.reader, note, repository.NoteDetailsOptions{IncludeTitle: true}); err != nil || record == nil {
			t.Errorf("GetNoteDetails(%d) = %v, %v", note, record, err)
		}
	}
	for _, note := range []int64{f.protected, f.deleted, f.outsideNote} {
		if record, err := r.GetUserShareNote(ctx, f.reader, note); err != nil || record != nil {
			t.Errorf("GetUserShareNote(%d) = %v, %v; want none", note, record, err)
		}
		if shared, err := r.SharedNoteWithUser(ctx, f.reader, note); err != nil || shared {
			t.Errorf("SharedNoteWithUser(%d) = %v, %v; want false", note, shared, err)
		}
		if record, err := r.GetNoteDetails(ctx, f.reader, note, repository.NoteDetailsOptions{}); err != nil || record != nil {
			t.Errorf("GetNoteDetails(%d) = %v, %v; want none", note, record, err)
		}
	}
	if record, err := r.GetUserShareNote(ctx, f.other, f.inTop); err != nil || record != nil {
		t.Errorf("other user reads %v, %v", record, err)
	}

	newNote := newTestNote(t, r, f.owner, "Later", &f.child)
	if shared, err := r.SharedNoteWithUser(ctx, f.reader, newNote); err != nil || !shared {
		t.Errorf("note added later = %v, %v", shared, err)
	}

	recipients, err := r.FindNoteShareUserIds(ctx, []int64{f.inChild, f.deleted, f.protected})
	if err != nil || !slices.Equal(recipients, []int{f.reader}) {
		t.Errorf("FindNoteShareUserIds = %v, %v", recipients, err)
	}
	if recipients, err := r.FindNoteShareUserIds(ctx, []int64{f.protected}); err != nil || len(recipients) != 0 {
		t.Errorf("FindNoteShareUserIds(protected) = %v, %v", recipients, err)
	}

	results, err := r.SearchSharedNotes(ctx, f.reader, repository.SearchFilters{Query: "in"})
	if err != nil || len(results) != 2 || results[0].Id != f.inTop || results[0].ShareId != 0 {
		t.Errorf("SearchSharedNotes = %+v, %v", results, err)
	}
}

func TestSharedGroupNavigation(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)
	f.share(t, r, f.top, f.reader)
	f.share(t, r, f.child, f.reader, f.other)

	groups, err := r.FindUserSharedGroups(ctx, f.reader)
	if err != nil || len(groups) != 2 || groups[0].Id != f.child || groups[1].Id != f.top || groups[0].UserName == "" {
		t.Errorf("FindUserSharedGroups = %+v, %v", groups, err)
	}

	for _, check := range []struct {
		user  int
		group int64
		want  bool
	}{
		{f.reader, f.top, true}, {f.reader, f.child, true}, {f.reader, f.outside, false},
		{f.other, f.child, true}, {f.other, f.top, false}, {f.owner, f.top, false},
	} {
		if got, err := r.UserCanReadGroup(ctx, check.user, check.group); err != nil || got != check.want {
			t.Errorf("UserCanReadGroup(%d, %d) = %v, %v", check.user, check.group, got, err)
		}
	}

	if users, err := r.FindGroupShareUserIds(ctx, f.child); err != nil || !slices.Equal(users, []int{f.reader, f.other}) {
		t.Errorf("FindGroupShareUserIds(child) = %v, %v", users, err)
	}
	if users, err := r.FindGroupShareUserIds(ctx, f.top); err != nil || !slices.Equal(users, []int{f.reader}) {
		t.Errorf("FindGroupShareUserIds(top) = %v, %v", users, err)
	}

	records, err := r.GetSharedTreeList(ctx, f.top)
	if err != nil || len(records) != 2 || records[0].Name != "Child" || records[0].HasChildren != 1 || records[1].Name != "In top" {
		t.Errorf("tree of top = %+v, %v", records, err)
	}
	records, err = r.GetSharedTreeList(ctx, f.child)
	if err != nil || len(records) != 1 || records[0].Name != "In child" {
		t.Errorf("tree of child = %+v, %v", records, err)
	}

	if err := r.DeleteGroup(ctx, f.owner, f.child); err != nil {
		t.Fatal(err)
	}
	if got, err := r.UserCanReadGroup(ctx, f.reader, f.child); err != nil || got {
		t.Errorf("deleted group readable: %v, %v", got, err)
	}
	if groups, err := r.FindUserSharedGroups(ctx, f.other); err != nil || len(groups) != 0 {
		t.Errorf("deleted group listed: %+v, %v", groups, err)
	}
}

func TestGroupPublicShares(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)

	link, err := r.CreateGroupPublicShare(ctx, f.top, nil)
	if err != nil {
		t.Fatal(err)
	}
	past := now() - 10
	expired, err := r.CreateGroupPublicShare(ctx, f.outside, &past)
	if err != nil {
		t.Fatal(err)
	}

	group, err := r.GetPublicShareGroup(ctx, link.Identifier)
	if err != nil || group == nil || group.Id != f.top || group.Name != "Top" {
		t.Errorf("GetPublicShareGroup = %+v, %v", group, err)
	}
	if group, err := r.GetPublicShareGroup(ctx, expired.Identifier); err != nil || group != nil {
		t.Errorf("expired link = %+v, %v", group, err)
	}

	for _, check := range []struct {
		group int64
		want  bool
	}{{f.top, true}, {f.child, true}, {f.outside, false}} {
		if got, err := r.PublicShareHasGroup(ctx, link.Identifier, check.group); err != nil || got != check.want {
			t.Errorf("PublicShareHasGroup(%d) = %v, %v", check.group, got, err)
		}
	}

	if note, err := r.GetPublicShareGroupNote(ctx, link.Identifier, f.inChild); err != nil || note == nil || note.Title != "In child" {
		t.Errorf("note in child = %+v, %v", note, err)
	}
	for _, id := range []int64{f.protected, f.deleted, f.outsideNote} {
		if note, err := r.GetPublicShareGroupNote(ctx, link.Identifier, id); err != nil || note != nil {
			t.Errorf("GetPublicShareGroupNote(%d) = %+v, %v; want none", id, note, err)
		}
	}

	removed, err := r.RemoveExpiredGroupPublicShares(ctx)
	if err != nil || len(removed) != 1 || removed[0].GroupId != f.outside || removed[0].OwnerId != f.owner {
		t.Errorf("RemoveExpiredGroupPublicShares = %+v, %v", removed, err)
	}
	if err := r.RemoveGroupPublicShare(ctx, f.outside, link.Id); err != nil {
		t.Fatal(err)
	}
	if data, _ := r.GetGroupShareData(ctx, f.top); len(data.Links) != 1 {
		t.Errorf("link removed through another group: %+v", data.Links)
	}
	if err := r.RemoveGroupPublicShare(ctx, f.top, link.Id); err != nil {
		t.Fatal(err)
	}
	if data, _ := r.GetGroupShareData(ctx, f.top); len(data.Links) != 0 {
		t.Errorf("links after removal = %+v", data.Links)
	}
}

func TestFindGroupNoteTexts(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)

	records, err := r.FindGroupNoteTexts(ctx, f.owner, f.top, 0, 10)
	if err != nil || len(records) != 2 || records[0].Id != f.inTop || records[1].Id != f.inChild || records[1].Note != "text of In child" {
		t.Errorf("FindGroupNoteTexts = %+v, %v", records, err)
	}
	if records, err := r.FindGroupNoteTexts(ctx, f.owner, f.top, f.inTop, 1); err != nil || len(records) != 1 || records[0].Id != f.inChild {
		t.Errorf("next page = %+v, %v", records, err)
	}
	if records, err := r.FindGroupNoteTexts(ctx, f.reader, f.top, 0, 10); err != nil || len(records) != 0 {
		t.Errorf("another user's group = %+v, %v", records, err)
	}
}

func TestLostGroupAccessRemovesRemindersAndNotifications(t *testing.T) {
	r := openTestRepository(t)
	ctx := context.Background()
	f := newGroupShareFixture(t, r)
	f.share(t, r, f.top, f.reader)
	direct := newTestNote(t, r, f.owner, "Direct", &f.outside)
	if _, err := r.SetUserShare(ctx, f.owner, direct, []int64{int64(f.reader)}); err != nil {
		t.Fatal(err)
	}

	for _, note := range []int64{f.inTop, f.inChild, direct} {
		setReminder(t, r, f.reader, note, repository.Reminder{Once: true, NextAt: now() + 3600})
		if _, err := r.CreateNotification(ctx, f.reader, `{"type":"reminder-received","payload":{"id":`+itoa(note)+`}}`); err != nil {
			t.Fatal(err)
		}
	}
	setReminder(t, r, f.owner, f.inTop, repository.Reminder{Once: true, NextAt: now() + 3600})
	if _, err := r.CreateNotification(ctx, f.reader, `{"type":"group-shared","payload":{"group_id":`+itoa(f.top)+`}}`); err != nil {
		t.Fatal(err)
	}

	reminders, err := r.FindUserReminderNotes(ctx, f.reader, repository.ReminderFilters{Limit: 10})
	if err != nil || len(reminders) != 3 {
		t.Fatalf("reader reminders = %+v, %v", reminders, err)
	}

	if err := r.UpdateNoteParent(ctx, f.owner, f.inChild, &f.outside); err != nil {
		t.Fatal(err)
	}
	if reminders, _ := r.FindUserReminderNotes(ctx, f.reader, repository.ReminderFilters{Limit: 10}); len(reminders) != 2 {
		t.Errorf("reminder of a moved note still listed: %+v", reminders)
	}
	if err := r.RemoveLostNoteAccess(ctx, []int{f.reader}); err != nil {
		t.Fatal(err)
	}
	if data, _ := r.GetNoteReminderData(ctx, f.reader, f.inChild); data != nil {
		t.Errorf("reminder of a moved note kept: %+v", data)
	}
	if got := notificationIds(t, r, f.reader); len(got) != 3 {
		t.Errorf("notifications after the move = %v", got)
	}

	if _, _, err := r.SetGroupUserShare(ctx, f.owner, f.top, nil); err != nil {
		t.Fatal(err)
	}
	if data, _ := r.GetNoteReminderData(ctx, f.reader, f.inTop); data != nil {
		t.Errorf("reminder kept after the share was removed: %+v", data)
	}
	if data, _ := r.GetNoteReminderData(ctx, f.reader, direct); data == nil {
		t.Error("reminder of a directly shared note was removed")
	}
	if data, _ := r.GetNoteReminderData(ctx, f.owner, f.inTop); data == nil {
		t.Error("owner lost the reminder")
	}
	if got := notificationIds(t, r, f.reader); len(got) != 1 {
		t.Errorf("notifications after the share was removed = %v", got)
	}
}
