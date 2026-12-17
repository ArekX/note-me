package jobprocessor

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"noteme/internal/components"
	"noteme/internal/components/jobs"
	"noteme/internal/components/repository"
	"noteme/internal/eventbus"
)

const (
	groupFilesFailedMessage = "Could not change the files, please try again."
	groupNotesPerPage       = 50
	filesPerUpdate          = 500
)

type groupFiles struct {
	repo repository.Repository
	bus  *eventbus.Bus
	log  *slog.Logger
}

func newGroupFiles(c *components.Components, log *slog.Logger) *groupFiles {
	return &groupFiles{repo: c.Repository, bus: c.Bus, log: log}
}

func (g *groupFiles) run(ctx context.Context, job *jobs.Job) error {
	payload, ok := job.Payload.(jobs.GroupFiles)
	if !ok {
		return fmt.Errorf("unexpected payload %T", job.Payload)
	}

	noteCount, err := g.apply(ctx, job.UserID, payload)
	pushCtx := context.WithoutCancel(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		g.bus.Publish(pushCtx, eventbus.GroupFilesPublicFailed{UserID: job.UserID, GroupID: payload.GroupID, Message: groupFilesFailedMessage})
		return err
	}
	g.bus.Publish(pushCtx, eventbus.GroupFilesPublicFinished{
		UserID:    job.UserID,
		GroupID:   payload.GroupID,
		IsPublic:  payload.IsPublic,
		NoteCount: noteCount,
	})
	return nil
}

// Only files the owner uploaded change; links to anyone else's stay as they are.
func (g *groupFiles) apply(ctx context.Context, userID int, payload jobs.GroupFiles) (int, error) {
	noteCount := 0
	var fromID int64
	for {
		notes, err := g.repo.GroupShares().FindGroupNoteTexts(ctx, userID, payload.GroupID, fromID, groupNotesPerPage)
		if err != nil {
			return 0, err
		}

		identifiers := []string{}
		for _, note := range notes {
			for _, match := range fileLink.FindAllStringSubmatch(note.Note, -1) {
				if !slices.Contains(identifiers, match[1]) {
					identifiers = append(identifiers, match[1])
				}
			}
		}
		for chunk := range slices.Chunk(identifiers, filesPerUpdate) {
			if err := g.repo.Files().UpdateMultipleFiles(ctx, userID, chunk, &payload.IsPublic); err != nil {
				return 0, err
			}
		}

		noteCount += len(notes)
		if len(notes) < groupNotesPerPage {
			return noteCount, nil
		}
		fromID = notes[len(notes)-1].Id
		if err := ctx.Err(); err != nil {
			return 0, err
		}
	}
}
