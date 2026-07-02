// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// DiscussionInput describes an inline diff comment to post on a merge request.
// File and Line are required. OldFile is only needed when the file was renamed
// (old_path differs from new_path). OldLine targets a deleted line; leave it
// zero for added/context lines.
type DiscussionInput struct {
	ProjectPath string
	MRIID       int
	File        string
	Line        int
	OldFile     string
	OldLine     int
	Body        string
}

// DiscussionResult is the result of a successfully created inline discussion.
type DiscussionResult struct {
	ID   string `json:"id"`
	Body string `json:"body"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// DeleteDiscussion deletes an inline discussion from a merge request.
// It fetches the discussion to obtain the first note ID and calls
// DeleteMergeRequestDiscussionNote, which removes the discussion entirely when
// only one note exists.
func DeleteDiscussion(client *gitlab.Client, projectPath string, mriid int, discussionID string) error {
	d, _, err := client.Discussions.GetMergeRequestDiscussion(projectPath, mriid, discussionID)
	if err != nil {
		return fmt.Errorf("discussion을 조회할 수 없습니다 (%s !%d %s): %w", projectPath, mriid, discussionID, err)
	}
	if len(d.Notes) == 0 {
		return fmt.Errorf("discussion에 note가 없습니다: %s", discussionID)
	}
	noteID := d.Notes[0].ID
	_, err = client.Discussions.DeleteMergeRequestDiscussionNote(projectPath, mriid, discussionID, noteID)
	if err != nil {
		return fmt.Errorf("discussion을 삭제할 수 없습니다 (%s !%d %s): %w", projectPath, mriid, discussionID, err)
	}
	return nil
}

// CreateDiscussion posts an inline discussion comment on the merge request
// identified by in.MRIID. It fetches diff_refs from the MR automatically so
// callers do not need to supply sha values.
func CreateDiscussion(client *gitlab.Client, in DiscussionInput) (*DiscussionResult, error) {
	mr, _, err := client.MergeRequests.GetMergeRequest(in.ProjectPath, in.MRIID, nil)
	if err != nil {
		return nil, fmt.Errorf("MR을 조회할 수 없습니다 (%s !%d): %w", in.ProjectPath, in.MRIID, err)
	}
	if mr.DiffRefs.BaseSha == "" {
		return nil, fmt.Errorf("MR에 diff_refs가 없습니다 (%s !%d): 아직 커밋이 없는 MR일 수 있습니다", in.ProjectPath, in.MRIID)
	}

	oldPath := in.File
	if in.OldFile != "" {
		oldPath = in.OldFile
	}

	pos := &gitlab.PositionOptions{
		BaseSHA:      gitlab.Ptr(mr.DiffRefs.BaseSha),
		StartSHA:     gitlab.Ptr(mr.DiffRefs.StartSha),
		HeadSHA:      gitlab.Ptr(mr.DiffRefs.HeadSha),
		PositionType: gitlab.Ptr("text"),
		NewPath:      gitlab.Ptr(in.File),
		NewLine:      gitlab.Ptr(in.Line),
		OldPath:      gitlab.Ptr(oldPath),
	}
	if in.OldLine > 0 {
		pos.OldLine = gitlab.Ptr(in.OldLine)
	}

	opt := &gitlab.CreateMergeRequestDiscussionOptions{
		Body:     gitlab.Ptr(in.Body),
		Position: pos,
	}

	d, _, err := client.Discussions.CreateMergeRequestDiscussion(in.ProjectPath, in.MRIID, opt)
	if err != nil {
		return nil, fmt.Errorf("인라인 댓글을 게시할 수 없습니다 (%s !%d): %w", in.ProjectPath, in.MRIID, err)
	}

	return &DiscussionResult{
		ID:   d.ID,
		Body: in.Body,
		File: in.File,
		Line: in.Line,
	}, nil
}
