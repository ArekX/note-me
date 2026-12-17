package routes

import (
	"net/http"
	"strconv"

	"noteme/internal/components"
	"noteme/internal/http/response"
)

const publicGroupNotFound = "Group not found."

type publicGroup struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	UserName string `json:"user_name"`
}

type publicTreeRecord struct {
	Type        string `json:"type"`
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	HasChildren int    `json:"has_children"`
}

type publicGroupTree struct {
	GroupId int64              `json:"group_id"`
	Records []publicTreeRecord `json:"records"`
}

// Anonymous, like PublicNote; protected and deleted notes are never listed.
func PublicGroup(c *components.Components, w http.ResponseWriter, r *http.Request) {
	record, err := c.Repository.GroupShares().GetPublicShareGroup(r.Context(), r.PathValue("identifier"))
	if err != nil {
		c.Log.Error("Could not load public group", "error", err)
		response.RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load the group."})
		return
	}
	if record == nil {
		response.RespondJSON(w, http.StatusNotFound, map[string]string{"error": publicGroupNotFound})
		return
	}
	response.RespondJSON(w, http.StatusOK, publicGroup{Id: record.Id, Name: record.Name, UserName: record.UserName})
}

func PublicGroupTree(c *components.Components, w http.ResponseWriter, r *http.Request) {
	identifier := r.PathValue("identifier")
	groupId, err := strconv.ParseInt(r.PathValue("groupId"), 10, 64)
	if err != nil {
		response.RespondJSON(w, http.StatusNotFound, map[string]string{"error": publicGroupNotFound})
		return
	}

	inShare, err := c.Repository.GroupShares().PublicShareHasGroup(r.Context(), identifier, groupId)
	if err != nil {
		c.Log.Error("Could not check public group", "error", err)
		response.RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load the group."})
		return
	}
	if !inShare {
		response.RespondJSON(w, http.StatusNotFound, map[string]string{"error": publicGroupNotFound})
		return
	}

	records, err := c.Repository.GroupShares().GetSharedTreeList(r.Context(), groupId)
	if err != nil {
		c.Log.Error("Could not load public group tree", "error", err)
		response.RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load the group."})
		return
	}
	tree := publicGroupTree{GroupId: groupId, Records: make([]publicTreeRecord, 0, len(records))}
	for _, record := range records {
		tree.Records = append(tree.Records, publicTreeRecord{Type: record.Type, Id: record.Id, Name: record.Name, HasChildren: record.HasChildren})
	}
	response.RespondJSON(w, http.StatusOK, tree)
}

func PublicGroupNote(c *components.Components, w http.ResponseWriter, r *http.Request) {
	noteId, err := strconv.ParseInt(r.PathValue("noteId"), 10, 64)
	if err != nil {
		response.RespondJSON(w, http.StatusNotFound, map[string]string{"error": "Note not found."})
		return
	}

	record, err := c.Repository.GroupShares().GetPublicShareGroupNote(r.Context(), r.PathValue("identifier"), noteId)
	if err != nil {
		c.Log.Error("Could not load public group note", "error", err)
		response.RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load the note."})
		return
	}
	if record == nil {
		response.RespondJSON(w, http.StatusNotFound, map[string]string{"error": "Note not found."})
		return
	}

	response.RespondJSON(w, http.StatusOK, publicNote{
		Id:          record.Id,
		Title:       record.Title,
		Note:        record.Note,
		IsEncrypted: record.IsEncrypted,
		UpdatedAt:   record.UpdatedAt,
		Tags:        record.Tags,
		UserName:    record.UserName,
	})
}
