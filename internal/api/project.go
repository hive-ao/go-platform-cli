// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"

	"go-gitlab-cli/internal/cache"
)

// GetProject fetches a single project by path ("group/name").
func GetProject(client *gitlab.Client, projectPath string) (*gitlab.Project, error) {
	project, _, err := client.Projects.GetProject(projectPath, nil)
	if err != nil {
		return nil, fmt.Errorf("프로젝트를 조회할 수 없습니다 (%s): %w", projectPath, err)
	}
	return project, nil
}

// ListProjectsInput filters the projects of a single group.
type ListProjectsInput struct {
	Group            string
	IncludeSubgroups bool
	Search           string
	Page             int
	PerPage          int
}

// ListProjects lists the projects under in.Group. The returned
// *gitlab.Response carries pagination metadata for AI 에이전트 모드's
// "meta" field.
func ListProjects(client *gitlab.Client, in ListProjectsInput) ([]*gitlab.Project, *gitlab.Response, error) {
	opt := &gitlab.ListGroupProjectsOptions{
		ListOptions:      gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
		IncludeSubGroups: gitlab.Ptr(in.IncludeSubgroups),
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}

	projects, resp, err := client.Groups.ListGroupProjects(in.Group, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("프로젝트 목록을 조회할 수 없습니다 (%s): %w", in.Group, err)
	}
	return projects, resp, nil
}

// CreateProjectInput describes a GitLab project to create.
type CreateProjectInput struct {
	Name                 string
	Group                string
	Visibility           string
	DefaultBranch        string
	InitializeWithReadme bool
	Settings             ProjectSettingsInput
}

// ProjectSettingsInput maps to GitLab Project API(EditProject)-level fields.
type ProjectSettingsInput struct {
	Wiki                                   bool
	Issues                                 bool
	MergeRequests                          bool
	RemoveSourceBranchAfterMerge           bool
	MergeMethod                            string
	ApprovalsBeforeMerge                   int
	OnlyAllowMergeIfPipelineSucceeds       bool
	OnlyAllowMergeIfAllDiscussionsResolved bool
}

// CreateProject creates a new GitLab project under in.Group.
func CreateProject(client *gitlab.Client, in CreateProjectInput) (*gitlab.Project, error) {
	namespaceID, err := resolveGroupID(client, in.Group)
	if err != nil {
		return nil, err
	}

	opt := &gitlab.CreateProjectOptions{
		Name:                             gitlab.Ptr(in.Name),
		NamespaceID:                      gitlab.Ptr(namespaceID),
		Visibility:                       gitlab.Ptr(gitlab.VisibilityValue(in.Visibility)),
		DefaultBranch:                    gitlab.Ptr(in.DefaultBranch),
		InitializeWithReadme:             gitlab.Ptr(in.InitializeWithReadme),
		WikiAccessLevel:                  accessLevel(in.Settings.Wiki),
		IssuesAccessLevel:                accessLevel(in.Settings.Issues),
		MergeRequestsAccessLevel:         accessLevel(in.Settings.MergeRequests),
		RemoveSourceBranchAfterMerge:     gitlab.Ptr(in.Settings.RemoveSourceBranchAfterMerge),
		MergeMethod:                      gitlab.Ptr(gitlab.MergeMethodValue(in.Settings.MergeMethod)),
		ApprovalsBeforeMerge:             gitlab.Ptr(in.Settings.ApprovalsBeforeMerge),
		OnlyAllowMergeIfPipelineSucceeds: gitlab.Ptr(in.Settings.OnlyAllowMergeIfPipelineSucceeds),
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(in.Settings.OnlyAllowMergeIfAllDiscussionsResolved),
	}

	project, _, err := client.Projects.CreateProject(opt)
	if err != nil {
		return nil, fmt.Errorf("프로젝트를 생성할 수 없습니다: %w", err)
	}
	return project, nil
}

// UpdateProjectInput describes fields to change on an existing project.
// Only non-nil fields are sent to GitLab; nil fields leave the existing
// value untouched.
type UpdateProjectInput struct {
	Visibility                             *string
	DefaultBranch                          *string
	Wiki                                   *bool
	Issues                                 *bool
	MergeRequests                          *bool
	RemoveSourceBranchAfterMerge           *bool
	MergeMethod                            *string
	ApprovalsBeforeMerge                   *int
	OnlyAllowMergeIfPipelineSucceeds       *bool
	OnlyAllowMergeIfAllDiscussionsResolved *bool
}

// UpdateProject updates the project identified by projectPath ("group/name").
func UpdateProject(client *gitlab.Client, projectPath string, in UpdateProjectInput) (*gitlab.Project, error) {
	opt := &gitlab.EditProjectOptions{}

	if in.Visibility != nil {
		opt.Visibility = gitlab.Ptr(gitlab.VisibilityValue(*in.Visibility))
	}
	if in.DefaultBranch != nil {
		opt.DefaultBranch = gitlab.Ptr(*in.DefaultBranch)
	}
	if in.Wiki != nil {
		opt.WikiAccessLevel = accessLevel(*in.Wiki)
	}
	if in.Issues != nil {
		opt.IssuesAccessLevel = accessLevel(*in.Issues)
	}
	if in.MergeRequests != nil {
		opt.MergeRequestsAccessLevel = accessLevel(*in.MergeRequests)
	}
	if in.RemoveSourceBranchAfterMerge != nil {
		opt.RemoveSourceBranchAfterMerge = gitlab.Ptr(*in.RemoveSourceBranchAfterMerge)
	}
	if in.MergeMethod != nil {
		opt.MergeMethod = gitlab.Ptr(gitlab.MergeMethodValue(*in.MergeMethod))
	}
	if in.ApprovalsBeforeMerge != nil {
		opt.ApprovalsBeforeMerge = gitlab.Ptr(*in.ApprovalsBeforeMerge)
	}
	if in.OnlyAllowMergeIfPipelineSucceeds != nil {
		opt.OnlyAllowMergeIfPipelineSucceeds = gitlab.Ptr(*in.OnlyAllowMergeIfPipelineSucceeds)
	}
	if in.OnlyAllowMergeIfAllDiscussionsResolved != nil {
		opt.OnlyAllowMergeIfAllDiscussionsAreResolved = gitlab.Ptr(*in.OnlyAllowMergeIfAllDiscussionsResolved)
	}

	project, _, err := client.Projects.EditProject(projectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("프로젝트를 수정할 수 없습니다 (%s): %w", projectPath, err)
	}
	return project, nil
}

// MoveProject transfers the project identified by projectPath to
// targetGroup. The project's numeric ID stays the same but its path
// changes, so callers must use the returned project (or its ID) for any
// further calls instead of the original projectPath.
func MoveProject(client *gitlab.Client, projectPath, targetGroup string) (*gitlab.Project, error) {
	opt := &gitlab.TransferProjectOptions{Namespace: targetGroup}

	project, _, err := client.Projects.TransferProject(projectPath, opt)
	if err != nil {
		return nil, fmt.Errorf("프로젝트를 그룹으로 이동할 수 없습니다 (%s -> %s): %w", projectPath, targetGroup, err)
	}
	return project, nil
}

// resolveGroupID resolves a group path to its numeric ID. Results are
// cached locally (see internal/cache) since this mapping almost never
// changes.
func resolveGroupID(client *gitlab.Client, groupPath string) (int, error) {
	host := client.BaseURL().Host
	if id, ok := cache.GetGroup(host, groupPath); ok {
		return id, nil
	}

	group, _, err := client.Groups.GetGroup(groupPath, nil)
	if err != nil {
		return 0, fmt.Errorf("그룹을 찾을 수 없습니다 (%s): %w", groupPath, err)
	}

	cache.SetGroup(host, groupPath, group.ID)
	return group.ID, nil
}

func accessLevel(enabled bool) *gitlab.AccessControlValue {
	if enabled {
		return gitlab.Ptr(gitlab.EnabledAccessControl)
	}
	return gitlab.Ptr(gitlab.DisabledAccessControl)
}
