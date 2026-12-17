package groups

import (
	"context"
	"encoding/json"
	"errors"

	"noteme/internal/components/jobs"
	"noteme/internal/components/repository"
	"noteme/internal/eventbus"
	"noteme/internal/http/validation"
	"noteme/internal/http/websocket"
	"noteme/internal/http/websocket/messages"
)

const (
	maxShareRecipients = 100
	groupFilesBusy     = "Too many background jobs are running, please try again later."
)

func (n *Namespace) registerSharing(hub *websocket.Hub) {
	hub.Handle(messages.NamespaceGroups, messages.GroupsGetShareData, n.getGroupShareData)
	hub.Handle(messages.NamespaceGroups, messages.GroupsShareToUsers, n.shareGroupToUsers)
	hub.Handle(messages.NamespaceGroups, messages.GroupsCreatePublicShare, n.createGroupPublicShare)
	hub.Handle(messages.NamespaceGroups, messages.GroupsRemovePublicShare, n.removeGroupPublicShare)
	hub.Handle(messages.NamespaceGroups, messages.GroupsFindShared, n.findSharedGroups)
	hub.Handle(messages.NamespaceGroups, messages.GroupsGetSharedTree, n.getSharedGroupTree)
	hub.Handle(messages.NamespaceGroups, messages.GroupsSetFilesPublic, n.setGroupFilesPublic)

	hub.HandleBackend(messages.NamespaceGroups, messages.GroupsNotifyFilesPublicFinished, notifyFilesPublicFinished)
	hub.HandleBackend(messages.NamespaceGroups, messages.GroupsNotifyFilesPublicFailed, notifyFilesPublicFailed)

	n.bus.Subscribe(func(ctx context.Context, e eventbus.GroupFilesPublicFinished) {
		hub.PushBackend(ctx, &messages.NotifyGroupFilesPublicFinished{
			Header:    messages.Header{Namespace: messages.NamespaceGroups, Type: messages.GroupsNotifyFilesPublicFinished},
			UserID:    int64(e.UserID),
			GroupID:   e.GroupID,
			IsPublic:  e.IsPublic,
			NoteCount: e.NoteCount,
		})
	})
	n.bus.Subscribe(func(ctx context.Context, e eventbus.GroupFilesPublicFailed) {
		hub.PushBackend(ctx, &messages.NotifyGroupFilesPublicFailed{
			Header:  messages.Header{Namespace: messages.NamespaceGroups, Type: messages.GroupsNotifyFilesPublicFailed},
			UserID:  int64(e.UserID),
			GroupID: e.GroupID,
			Message: e.Message,
		})
	})
	n.bus.Subscribe(func(ctx context.Context, e eventbus.GroupPublicShareExpired) {
		hub.PushBackend(ctx, &messages.NotifyDataChanged{
			Header:  messages.Header{Namespace: messages.NamespaceChanges, Type: messages.ChangesNotifyDataChanged},
			UserIDs: []int{e.OwnerID},
			Entity:  messages.EntityGroupShare,
			IDs:     []any{e.GroupID},
		})
	})
}

func (n *Namespace) requireOwnGroup(ctx context.Context, userID int, groupID int64) error {
	exists, err := n.repo.Groups().GroupExists(ctx, userID, groupID)
	if err != nil {
		return err
	}
	if !exists {
		return websocket.NewClientError(repository.ErrGroupNotFound.Error())
	}
	return nil
}

func publicGroupShareRecord(record repository.PublicGroupShareRecord) messages.PublicGroupShareRecord {
	return messages.PublicGroupShareRecord{
		ID:         record.Id,
		GroupID:    record.GroupId,
		Identifier: record.Identifier,
		CreatedAt:  record.CreatedAt,
		ExpiresAt:  record.ExpiresAt,
	}
}

func (n *Namespace) getGroupShareData(ctx context.Context, req *websocket.Request) error {
	var msg messages.GetGroupShareData
	if err := req.Decode(&msg); err != nil {
		return err
	}
	if err := n.requireOwnGroup(ctx, req.Client.UserID, msg.GroupID); err != nil {
		return err
	}

	data, err := n.repo.GroupShares().GetGroupShareData(ctx, msg.GroupID)
	if err != nil {
		return err
	}

	response := &messages.GetGroupShareDataResponse{
		Header: messages.Header{Type: messages.GroupsGetShareDataResponse},
		Users:  make([]messages.PickUserRecord, 0, len(data.Users)),
		Links:  make([]messages.PublicGroupShareRecord, 0, len(data.Links)),
	}
	for _, user := range data.Users {
		response.Users = append(response.Users, messages.PickUserRecord{ID: user.Id, Name: user.Name, Username: user.Username})
	}
	for _, link := range data.Links {
		response.Links = append(response.Links, publicGroupShareRecord(link))
	}
	return req.Respond(ctx, response)
}

func (n *Namespace) shareGroupToUsers(ctx context.Context, req *websocket.Request) error {
	var msg messages.ShareGroupToUsers
	if err := req.Decode(&msg); err != nil {
		return err
	}
	var issues validation.Issues
	if issues.MaxItems("user_ids", len(msg.UserIDs), maxShareRecipients, ""); len(issues) > 0 {
		return issues
	}

	userID := req.Client.UserID
	group, err := n.repo.Groups().GetGroupById(ctx, userID, msg.GroupID)
	if err != nil {
		return err
	}
	if group == nil {
		return websocket.NewClientError(repository.ErrGroupNotFound.Error())
	}

	added, removed, err := n.repo.GroupShares().SetGroupUserShare(ctx, userID, msg.GroupID, msg.UserIDs)
	if err != nil {
		return err
	}

	req.RespondToUser(ctx, &messages.ShareGroupToUsersResponse{Header: messages.Header{Type: messages.GroupsShareToUsersResponse}})
	changed := removed
	for _, id := range added {
		changed = append(changed, int(id))
	}
	if len(changed) > 0 {
		req.Hub.SendToUsers(ctx, changed, messages.NewDataChanged(messages.EntityGroupShare, msg.GroupID))
	}
	if len(added) == 0 {
		return nil
	}

	owner, err := n.repo.Users().GetUserById(ctx, userID)
	if err != nil || owner == nil {
		return err
	}
	payload, err := json.Marshal(messages.GroupSharedData{GroupID: group.Id, Name: group.Name, UserName: owner.Name})
	if err != nil {
		return err
	}
	data, err := json.Marshal(messages.NotificationData{Type: "group-shared", Payload: payload})
	if err != nil {
		return err
	}
	for _, recipient := range added {
		record, err := n.repo.Notifications().CreateNotification(ctx, int(recipient), string(data))
		if err != nil {
			return err
		}
		n.bus.Publish(ctx, eventbus.NotificationCreated{
			ID:        record.Id,
			UserID:    record.UserId,
			Data:      record.Data,
			CreatedAt: record.CreatedAt,
		})
	}
	return nil
}

func (n *Namespace) createGroupPublicShare(ctx context.Context, req *websocket.Request) error {
	var msg messages.CreateGroupPublicShare
	if err := req.Decode(&msg); err != nil {
		return err
	}
	if err := n.requireOwnGroup(ctx, req.Client.UserID, msg.GroupID); err != nil {
		return err
	}

	record, err := n.repo.GroupShares().CreateGroupPublicShare(ctx, msg.GroupID, msg.ExpiresAt)
	if err != nil {
		return err
	}

	req.RespondToUser(ctx, &messages.CreateGroupPublicShareResponse{
		Header: messages.Header{Type: messages.GroupsCreatePublicShareResponse},
		Record: publicGroupShareRecord(*record),
	})
	return nil
}

func (n *Namespace) removeGroupPublicShare(ctx context.Context, req *websocket.Request) error {
	var msg messages.RemoveGroupPublicShare
	if err := req.Decode(&msg); err != nil {
		return err
	}
	if err := n.requireOwnGroup(ctx, req.Client.UserID, msg.GroupID); err != nil {
		return err
	}
	if err := n.repo.GroupShares().RemoveGroupPublicShare(ctx, msg.GroupID, msg.ID); err != nil {
		return err
	}

	req.RespondToUser(ctx, &messages.RemoveGroupPublicShareResponse{
		Header:    messages.Header{Type: messages.GroupsRemovePublicShareResponse},
		RemovedID: msg.ID,
	})
	return nil
}

func (n *Namespace) findSharedGroups(ctx context.Context, req *websocket.Request) error {
	records, err := n.repo.GroupShares().FindUserSharedGroups(ctx, req.Client.UserID)
	if err != nil {
		return err
	}

	response := &messages.FindSharedGroupsResponse{
		Header:  messages.Header{Type: messages.GroupsFindSharedResponse},
		Records: make([]messages.SharedGroupRecord, 0, len(records)),
	}
	for _, record := range records {
		response.Records = append(response.Records, messages.SharedGroupRecord{
			ID:        record.Id,
			ShareID:   record.ShareId,
			Name:      record.Name,
			UserName:  record.UserName,
			CreatedAt: record.CreatedAt,
		})
	}
	return req.Respond(ctx, response)
}

func (n *Namespace) getSharedGroupTree(ctx context.Context, req *websocket.Request) error {
	var msg messages.GetSharedGroupTree
	if err := req.Decode(&msg); err != nil {
		return err
	}

	readable, err := n.repo.GroupShares().UserCanReadGroup(ctx, req.Client.UserID, msg.GroupID)
	if err != nil {
		return err
	}
	if !readable {
		return websocket.NewClientError(repository.ErrGroupNotFound.Error())
	}

	records, err := n.repo.GroupShares().GetSharedTreeList(ctx, msg.GroupID)
	if err != nil {
		return err
	}
	response := &messages.GetSharedGroupTreeResponse{
		Header:  messages.Header{Type: messages.GroupsGetSharedTreeResponse},
		GroupID: msg.GroupID,
		Records: make([]messages.TreeRecord, 0, len(records)),
	}
	for _, record := range records {
		response.Records = append(response.Records, messages.TreeRecord{
			Type:        record.Type,
			ID:          record.Id,
			Name:        record.Name,
			IsEncrypted: record.IsEncrypted,
			HasChildren: record.HasChildren,
		})
	}
	return req.Respond(ctx, response)
}

func (n *Namespace) setGroupFilesPublic(ctx context.Context, req *websocket.Request) error {
	var msg messages.SetGroupFilesPublic
	if err := req.Decode(&msg); err != nil {
		return err
	}
	if err := n.requireOwnGroup(ctx, req.Client.UserID, msg.GroupID); err != nil {
		return err
	}

	jobID, err := n.jobs.Enqueue(jobs.SetGroupFilesPublic, req.Client.UserID, jobs.GroupFiles{GroupID: msg.GroupID, IsPublic: msg.IsPublic})
	if errors.Is(err, jobs.ErrQueueFull) {
		return websocket.NewClientError(groupFilesBusy)
	}
	if err != nil {
		return err
	}

	return req.Respond(ctx, &messages.SetGroupFilesPublicResponse{
		Header: messages.Header{Type: messages.GroupsSetFilesPublicResponse},
		JobID:  jobID,
	})
}

func notifyFilesPublicFinished(ctx context.Context, req *websocket.Request) error {
	var msg messages.NotifyGroupFilesPublicFinished
	if err := req.Decode(&msg); err != nil {
		return err
	}
	req.Hub.SendToUser(ctx, int(msg.UserID), &messages.GroupFilesPublicFinished{
		Header:    messages.Header{Namespace: messages.NamespaceGroups, Type: messages.GroupsFilesPublicFinished},
		GroupID:   msg.GroupID,
		IsPublic:  msg.IsPublic,
		NoteCount: msg.NoteCount,
	})
	req.Hub.SendToUser(ctx, int(msg.UserID), messages.NewDataChanged[int64](messages.EntityFile))
	return nil
}

func notifyFilesPublicFailed(ctx context.Context, req *websocket.Request) error {
	var msg messages.NotifyGroupFilesPublicFailed
	if err := req.Decode(&msg); err != nil {
		return err
	}
	req.Hub.SendToUser(ctx, int(msg.UserID), &messages.GroupFilesPublicFailed{
		Header:  messages.Header{Namespace: messages.NamespaceGroups, Type: messages.GroupsFilesPublicFailed},
		GroupID: msg.GroupID,
		Message: msg.Message,
	})
	return nil
}
