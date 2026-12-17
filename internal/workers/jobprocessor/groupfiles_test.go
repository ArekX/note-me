package jobprocessor

import (
	"context"
	"io"
	"testing"

	"noteme/internal/components/jobs"
	"noteme/internal/components/repository"
	"noteme/internal/eventbus"
	"noteme/internal/logger"
)

func TestGroupFilesChangesOnlyTheOwnersLinkedFiles(t *testing.T) {
	f := setupExport(t)
	ctx := context.Background()
	other, err := f.repo.Users().CreateUserRecord(ctx, repository.NewUserRecord{Name: "Other", Username: "other", Password: password, Role: "user", Timezone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []struct {
		identifier string
		userID     int
	}{{"in-top", f.userID}, {"in-child", f.userID}, {"outside", f.userID}, {"protected", f.userID}, {"foreign", other}} {
		if err := f.repo.Files().CreateFileRecord(ctx, repository.NewFileRecord{Identifier: file.identifier, Name: "a.png", UserId: file.userID, Size: 1, MimeType: "image/png"}); err != nil {
			t.Fatal(err)
		}
		if err := f.repo.Files().MarkFileReady(ctx, file.identifier); err != nil {
			t.Fatal(err)
		}
	}

	top := f.group(t, "Top", nil)
	child := f.group(t, "Child", top)
	outside := f.group(t, "Outside", nil)
	f.note(t, "Top note", "![a](/file/in-top) [b](https://example.com/file/foreign)", top, false)
	f.note(t, "Child note", "[c](/file/in-child)", child, false)
	f.note(t, "Protected", "[d](/file/protected)", child, true)
	f.note(t, "Outside", "[e](/file/outside)", outside, false)

	finished := []eventbus.GroupFilesPublicFinished{}
	bus := eventbus.New()
	bus.Subscribe(func(_ context.Context, e eventbus.GroupFilesPublicFinished) { finished = append(finished, e) })
	job := &groupFiles{repo: f.repo, bus: bus, log: logger.New(logger.Options{Level: "ERROR", Output: io.Discard})}

	queue := jobs.New()
	if _, err := queue.Enqueue(jobs.SetGroupFilesPublic, f.userID, jobs.GroupFiles{GroupID: *top, IsPublic: true}); err != nil {
		t.Fatal(err)
	}
	if err := job.run(ctx, <-queue.Pending()); err != nil {
		t.Fatal(err)
	}
	if len(finished) != 1 || finished[0].NoteCount != 2 || !finished[0].IsPublic || finished[0].UserID != f.userID {
		t.Errorf("finished = %+v", finished)
	}

	for identifier, want := range map[string]bool{"in-top": true, "in-child": true, "outside": false, "protected": false, "foreign": false} {
		file, err := f.repo.Files().GetFileData(ctx, identifier)
		if err != nil || file == nil || file.IsPublic != want {
			t.Errorf("%s public = %+v, %v; want %v", identifier, file, err, want)
		}
	}
}
