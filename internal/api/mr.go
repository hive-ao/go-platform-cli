// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// ListMergeRequestsInput filters the merge requests of a single project.
type ListMergeRequestsInput struct {
	ProjectPath  string
	State        string
	Assignee     string
	Labels       []string
	SourceBranch string
	TargetBranch string
	Author       string
	Page         int
	PerPage      int
	OrderBy      string
	Sort         string
}

// ListMergeRequests lists the merge requests of in.ProjectPath. The
// returned *gitlab.Response carries pagination metadata (TotalItems,
// CurrentPage, ItemsPerPage) for AI 에이전트 모드's "meta" field.
func ListMergeRequests(client *gitlab.Client, in ListMergeRequestsInput) ([]*gitlab.MergeRequest, *gitlab.Response, error) {
	opt := &gitlab.ListProjectMergeRequestsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.State != "" {
		opt.State = gitlab.Ptr(in.State)
	}
	if in.SourceBranch != "" {
		opt.SourceBranch = gitlab.Ptr(in.SourceBranch)
	}
	if in.TargetBranch != "" {
		opt.TargetBranch = gitlab.Ptr(in.TargetBranch)
	}
	if in.Author != "" {
		opt.AuthorUsername = gitlab.Ptr(in.Author)
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.Assignee != "" {
		userID, err := ResolveUserID(client, in.Assignee)
		if err != nil {
			return nil, nil, err
		}
		opt.AssigneeID = gitlab.AssigneeID(userID)
	}

	mrs, resp, err := client.MergeRequests.ListProjectMergeRequests(in.ProjectPath, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("MR 목록을 조회할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return mrs, resp, nil
}

// ListGroupMergeRequestsInput filters the merge requests across every
// project in a group (including subgroups, per GitLab's default).
type ListGroupMergeRequestsInput struct {
	Group        string
	State        string
	Assignee     string
	Labels       []string
	SourceBranch string
	TargetBranch string
	Author       string
	Page         int
	PerPage      int
	OrderBy      string
	Sort         string
}

// ListGroupMergeRequests lists the merge requests across every project in
// in.Group — use this for "전체 MR 조회" instead of scoping to a single
// project. The returned *gitlab.Response carries pagination metadata.
func ListGroupMergeRequests(client *gitlab.Client, in ListGroupMergeRequestsInput) ([]*gitlab.MergeRequest, *gitlab.Response, error) {
	opt := &gitlab.ListGroupMergeRequestsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.State != "" {
		opt.State = gitlab.Ptr(in.State)
	}
	if in.SourceBranch != "" {
		opt.SourceBranch = gitlab.Ptr(in.SourceBranch)
	}
	if in.TargetBranch != "" {
		opt.TargetBranch = gitlab.Ptr(in.TargetBranch)
	}
	if in.Author != "" {
		opt.AuthorUsername = gitlab.Ptr(in.Author)
	}
	if in.OrderBy != "" {
		opt.OrderBy = gitlab.Ptr(in.OrderBy)
	}
	if in.Sort != "" {
		opt.Sort = gitlab.Ptr(in.Sort)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.Assignee != "" {
		userID, err := ResolveUserID(client, in.Assignee)
		if err != nil {
			return nil, nil, err
		}
		opt.AssigneeID = gitlab.AssigneeID(userID)
	}

	mrs, resp, err := client.MergeRequests.ListGroupMergeRequests(in.Group, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("그룹 MR 목록을 조회할 수 없습니다 (%s): %w", in.Group, err)
	}
	return mrs, resp, nil
}

// GetMergeRequest fetches a single merge request by IID.
func GetMergeRequest(client *gitlab.Client, projectPath string, iid int) (*gitlab.MergeRequest, error) {
	mr, _, err := client.MergeRequests.GetMergeRequest(projectPath, iid, nil)
	if err != nil {
		return nil, fmt.Errorf("MR을 조회할 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}
	return mr, nil
}

// CreateMergeRequestInput describes a merge request to create.
type CreateMergeRequestInput struct {
	ProjectPath        string
	Title              string
	Description        string
	SourceBranch       string
	TargetBranch       string
	Assignee           string
	Labels             []string
	RemoveSourceBranch bool
	Squash             bool
	Draft              bool
}

// CreateMergeRequest opens a new merge request.
func CreateMergeRequest(client *gitlab.Client, in CreateMergeRequestInput) (*gitlab.MergeRequest, error) {
	title := in.Title
	if in.Draft && !isDraftTitle(title) {
		title = "Draft: " + title
	}

	opt := &gitlab.CreateMergeRequestOptions{
		Title:              gitlab.Ptr(title),
		SourceBranch:       gitlab.Ptr(in.SourceBranch),
		TargetBranch:       gitlab.Ptr(in.TargetBranch),
		RemoveSourceBranch: gitlab.Ptr(in.RemoveSourceBranch),
		Squash:             gitlab.Ptr(in.Squash),
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if len(in.Labels) > 0 {
		labels := gitlab.LabelOptions(in.Labels)
		opt.Labels = &labels
	}
	if in.Assignee != "" {
		userID, err := ResolveUserID(client, in.Assignee)
		if err != nil {
			return nil, err
		}
		opt.AssigneeID = gitlab.Ptr(userID)
	}

	mr, _, err := client.MergeRequests.CreateMergeRequest(in.ProjectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("MR을 생성할 수 없습니다 (%s): %w", in.ProjectPath, err)
	}
	return mr, nil
}

// UpdateMergeRequestInput describes fields to change on an existing merge
// request. Only non-nil fields are sent to GitLab; nil fields leave the
// existing value untouched.
type UpdateMergeRequestInput struct {
	Title              *string
	Description        *string
	TargetBranch       *string
	Assignee           *string
	AddLabels          []string
	RemoveLabels       []string
	RemoveSourceBranch *bool
	Squash             *bool
}

// UpdateMergeRequest updates the merge request identified by iid.
func UpdateMergeRequest(client *gitlab.Client, projectPath string, iid int, in UpdateMergeRequestInput) (*gitlab.MergeRequest, error) {
	opt := &gitlab.UpdateMergeRequestOptions{}

	if in.Title != nil {
		opt.Title = gitlab.Ptr(*in.Title)
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}
	if in.TargetBranch != nil {
		opt.TargetBranch = gitlab.Ptr(*in.TargetBranch)
	}
	if in.RemoveSourceBranch != nil {
		opt.RemoveSourceBranch = gitlab.Ptr(*in.RemoveSourceBranch)
	}
	if in.Squash != nil {
		opt.Squash = gitlab.Ptr(*in.Squash)
	}
	if len(in.AddLabels) > 0 {
		labels := gitlab.LabelOptions(in.AddLabels)
		opt.AddLabels = &labels
	}
	if len(in.RemoveLabels) > 0 {
		labels := gitlab.LabelOptions(in.RemoveLabels)
		opt.RemoveLabels = &labels
	}
	if in.Assignee != nil {
		userID, err := ResolveUserID(client, *in.Assignee)
		if err != nil {
			return nil, err
		}
		opt.AssigneeID = gitlab.Ptr(userID)
	}

	mr, _, err := client.MergeRequests.UpdateMergeRequest(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("MR을 수정할 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}
	return mr, nil
}

// CloseMergeRequest transitions the merge request to the closed state.
func CloseMergeRequest(client *gitlab.Client, projectPath string, iid int) (*gitlab.MergeRequest, error) {
	opt := &gitlab.UpdateMergeRequestOptions{StateEvent: gitlab.Ptr("close")}

	mr, _, err := client.MergeRequests.UpdateMergeRequest(projectPath, iid, opt)
	if err != nil {
		return nil, fmt.Errorf("MR을 닫을 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}
	return mr, nil
}

// DeleteMergeRequest permanently deletes the merge request.
func DeleteMergeRequest(client *gitlab.Client, projectPath string, iid int) error {
	if _, err := client.MergeRequests.DeleteMergeRequest(projectPath, iid); err != nil {
		return fmt.Errorf("MR을 삭제할 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}
	return nil
}

// DiffRefs holds the three SHA values GitLab requires to anchor an inline
// discussion comment to a specific position in the diff.
type DiffRefs struct {
	BaseSHA  string `json:"base_sha"`
	HeadSHA  string `json:"head_sha"`
	StartSHA string `json:"start_sha"`
}

// DiffChange is a single file's change set returned by GetMergeRequestDiffs.
type DiffChange struct {
	OldPath     string `json:"old_path"`
	NewPath     string `json:"new_path"`
	NewFile     bool   `json:"new_file"`
	RenamedFile bool   `json:"renamed_file"`
	DeletedFile bool   `json:"deleted_file"`
	Diff        string `json:"diff"`
}

// MRDiff bundles the diff references (needed for inline comments) with the
// per-file change sets returned by GetMergeRequestDiffs.
type MRDiff struct {
	DiffRefs DiffRefs     `json:"diff_refs"`
	Changes  []DiffChange `json:"changes"`
}

// GetMergeRequestDiffs returns the diff of the merge request identified by
// iid, including the diff_refs required to post inline discussion comments.
func GetMergeRequestDiffs(client *gitlab.Client, projectPath string, iid int) (*MRDiff, error) {
	mr, _, err := client.MergeRequests.GetMergeRequestChanges(projectPath, iid, nil)
	if err != nil {
		return nil, fmt.Errorf("MR diff를 조회할 수 없습니다 (%s !%d): %w", projectPath, iid, err)
	}

	refs := DiffRefs{
		BaseSHA:  mr.DiffRefs.BaseSha,
		HeadSHA:  mr.DiffRefs.HeadSha,
		StartSHA: mr.DiffRefs.StartSha,
	}

	changes := make([]DiffChange, len(mr.Changes))
	for i, c := range mr.Changes {
		changes[i] = DiffChange{
			OldPath:     c.OldPath,
			NewPath:     c.NewPath,
			NewFile:     c.NewFile,
			RenamedFile: c.RenamedFile,
			DeletedFile: c.DeletedFile,
			Diff:        c.Diff,
		}
	}

	return &MRDiff{DiffRefs: refs, Changes: changes}, nil
}

func isDraftTitle(title string) bool {
	return strings.HasPrefix(title, "Draft:") || strings.HasPrefix(title, "WIP:")
}
