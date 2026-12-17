package groups

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"noteme/internal/eventbus"
	"noteme/internal/http/websocket/handlers/handlerstest"
)

func TestShareGroupToUsers(t *testing.T) {
	s := newServer(t)
	conn := s.Dial(t, handlerstest.AdminID)
	reader := s.AddUser(t, "reader")
	readerConn := s.Dial(t, reader)

	created := make(chan eventbus.NotificationCreated, 4)
	s.C.Bus.Subscribe(func(_ context.Context, e eventbus.NotificationCreated) { created <- e })

	top := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroup","data":{"name":"Top","parent_id":null}}`)["record"].(map[string]any)["id"]
	topID := handlerstest.Encode(t, top)
	handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroup","data":{"name":"Child","parent_id":`+topID+`}}`)
	inTop := s.CreateNote(t, handlerstest.AdminID, "Plan", ptr(int64(top.(float64))))

	if response := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"shareGroupToUsers","group_id":`+topID+`,"user_ids":[1]}`); response["message"] != "Group does not exist!" {
		t.Errorf("foreign share = %v", response)
	}
	if response := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"getSharedGroupTree","group_id":`+topID+`}`); response["message"] != "Group does not exist!" {
		t.Errorf("tree before the share = %v", response)
	}

	if response := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"shareGroupToUsers","group_id":`+topID+`,"user_ids":[`+handlerstest.Encode(t, reader)+`]}`); response["type"] != "shareGroupToUsersResponse" {
		t.Fatalf("share = %v", response)
	}
	handlerstest.ExpectDataChanged(t, readerConn, "groupShare", "["+topID+"]")

	select {
	case e := <-created:
		var data map[string]any
		if err := json.Unmarshal([]byte(e.Data), &data); err != nil {
			t.Fatal(err)
		}
		if e.UserID != reader || handlerstest.Encode(t, data) != `{"payload":{"group_id":`+topID+`,"name":"Top","user_name":"Administrator"},"type":"group-shared"}` {
			t.Errorf("notification = %+v", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no notification")
	}

	shareData := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"getGroupShareData","group_id":`+topID+`}`)
	if users := shareData["users"].([]any); len(users) != 1 || len(shareData["links"].([]any)) != 0 {
		t.Errorf("share data = %v", shareData)
	}

	found := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"findSharedGroups"}`)
	if records := found["records"].([]any); len(records) != 1 || records[0].(map[string]any)["name"] != "Top" || records[0].(map[string]any)["user_name"] != "Administrator" {
		t.Errorf("shared groups = %v", found)
	}

	tree := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"getSharedGroupTree","group_id":`+topID+`}`)
	if got := handlerstest.Encode(t, tree["records"]); got != `[{"has_children":0,"id":2,"is_encrypted":0,"name":"Child","type":"group"},{"has_children":0,"id":`+handlerstest.Encode(t, inTop)+`,"is_encrypted":0,"name":"Plan","type":"note"}]` {
		t.Errorf("shared tree = %s", got)
	}

	handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroup","data":{"name":"Later","parent_id":`+topID+`}}`)
	handlerstest.ExpectDataChanged(t, readerConn, "group", "["+topID+"]")

	if response := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"shareGroupToUsers","group_id":`+topID+`,"user_ids":[]}`); response["type"] != "shareGroupToUsersResponse" {
		t.Fatalf("unshare = %v", response)
	}
	handlerstest.ExpectDataChanged(t, readerConn, "groupShare", "["+topID+"]")
	if response := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"getSharedGroupTree","group_id":`+topID+`}`); response["message"] != "Group does not exist!" {
		t.Errorf("tree after the share was removed = %v", response)
	}
}

func TestGroupPublicShareLinks(t *testing.T) {
	s := newServer(t)
	conn := s.Dial(t, handlerstest.AdminID)
	handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroup","data":{"name":"Top","parent_id":null}}`)

	created := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroupPublicShare","group_id":1,"expires_at":null}`)
	record := created["record"].(map[string]any)
	if created["type"] != "createGroupPublicShareResponse" || record["group_id"] != float64(1) || len(record["identifier"].(string)) != 36 {
		t.Fatalf("create = %v", created)
	}

	removed := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"removeGroupPublicShare","group_id":1,"id":`+handlerstest.Encode(t, record["id"])+`}`)
	if removed["type"] != "removeGroupPublicShareResponse" || removed["removed_id"] != record["id"] {
		t.Errorf("remove = %v", removed)
	}
	if links := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"getGroupShareData","group_id":1}`)["links"].([]any); len(links) != 0 {
		t.Errorf("links after remove = %v", links)
	}
}

func TestSetGroupFilesPublicStartsAJob(t *testing.T) {
	s := newServer(t)
	conn := s.Dial(t, handlerstest.AdminID)
	reader := s.AddUser(t, "reader")
	readerConn := s.Dial(t, reader)
	handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"createGroup","data":{"name":"Top","parent_id":null}}`)

	if response := handlerstest.Request(t, readerConn, `{"requestId":"r","namespace":"groups","type":"setGroupFilesPublic","group_id":1,"is_public":true}`); response["message"] != "Group does not exist!" {
		t.Errorf("foreign group = %v", response)
	}
	response := handlerstest.Request(t, conn, `{"requestId":"r","namespace":"groups","type":"setGroupFilesPublic","group_id":1,"is_public":true}`)
	if response["type"] != "setGroupFilesPublicResponse" || len(response["job_id"].(string)) != 36 {
		t.Errorf("start = %v", response)
	}

	s.C.Bus.Publish(context.Background(), eventbus.GroupFilesPublicFinished{UserID: handlerstest.AdminID, GroupID: 1, IsPublic: true, NoteCount: 3})
	finished := handlerstest.ExpectType(t, conn, "groupFilesPublicFinished")
	if finished["group_id"] != float64(1) || finished["note_count"] != float64(3) || finished["is_public"] != true {
		t.Errorf("finished = %v", finished)
	}
	handlerstest.ExpectDataChanged(t, conn, "file", "[]")
}

func ptr[T any](value T) *T {
	return &value
}
