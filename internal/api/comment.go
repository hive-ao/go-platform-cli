// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListCommentsInput filters the comments (notes) of a single merge request.
type ListCommentsInput struct {
	ProjectPath     string
	MergeRequestIID int
	IncludeSystem   bool
	Page            int
	PerPage         int
}

// ListComments lists the comments of a merge request. System notes (e.g.
// "changed the description") are excluded unless in.IncludeSystem is true —
// the GitLab Notes API has no server-side filter for this, so it is applied
// client-side. The returned *gitlab.Response carries pagination metadata
// for AI 에이전트 모드's "meta" field.
func ListComments(client *gitlab.Client, in ListCommentsInput) ([]*gitlab.Note, *gitlab.Response, error) {
	opt := &gitlab.ListMergeRequestNotesOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}

	notes, resp, err := client.Notes.ListMergeRequestNotes(in.ProjectPath, in.MergeRequestIID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("댓글 목록을 조회할 수 없습니다 (%s !%d): %w", in.ProjectPath, in.MergeRequestIID, err)
	}

	if in.IncludeSystem {
		return notes, resp, nil
	}

	filtered := notes[:0]
	for _, n := range notes {
		if !n.System {
			filtered = append(filtered, n)
		}
	}
	return filtered, resp, nil
}

// GetComment fetches a single comment by note ID.
func GetComment(client *gitlab.Client, projectPath string, iid, noteID int) (*gitlab.Note, error) {
	note, _, err := client.Notes.GetMergeRequestNote(projectPath, iid, noteID)
	if err != nil {
		return nil, fmt.Errorf("댓글을 조회할 수 없습니다 (%s !%d, note %d): %w", projectPath, iid, noteID, err)
	}
	return note, nil
}

// CreateComment posts a new comment on a merge request.
func CreateComment(client *gitlab.Client, projectPath string, iid int, body string) (*gitlab.Note, error) {
	opt := &gitlab.CreateMergeRequestNoteOptions{Body: gitlab.Ptr(body)}

	note, _, err := client.Notes.CreateMergeRequestNote(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("댓글을 작성할 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}
	return note, nil
}

// UpdateComment changes the body of an existing comment.
func UpdateComment(client *gitlab.Client, projectPath string, iid, noteID int, body string) (*gitlab.Note, error) {
	opt := &gitlab.UpdateMergeRequestNoteOptions{Body: gitlab.Ptr(body)}

	note, _, err := client.Notes.UpdateMergeRequestNote(projectPath, iid, noteID, opt)
	if err != nil {
		return nil, fmt.Errorf("댓글을 수정할 수 없습니다 (%s !%d, note %d): %w", projectPath, iid, noteID, err)
	}
	return note, nil
}

// DeleteComment permanently deletes a comment.
func DeleteComment(client *gitlab.Client, projectPath string, iid, noteID int) error {
	if _, err := client.Notes.DeleteMergeRequestNote(projectPath, iid, noteID); err != nil {
		return fmt.Errorf("댓글을 삭제할 수 없습니다 (%s !%d, note %d): %w", projectPath, iid, noteID, err)
	}
	return nil
}
