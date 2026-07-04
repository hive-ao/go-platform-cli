// @author Seok Kyun. Choi.
// @since 2026-07-04
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// ListGroupsInput filters the groups accessible to the authenticated user.
type ListGroupsInput struct {
	Search  string
	Page    int
	PerPage int
}

// ListGroups lists the groups accessible to the authenticated user. The
// returned *gitlab.Response carries pagination metadata for AI 에이전트
// 모드's "meta" field.
func ListGroups(client *gitlab.Client, in ListGroupsInput) ([]*gitlab.Group, *gitlab.Response, error) {
	opt := &gitlab.ListGroupsOptions{
		ListOptions: gitlab.ListOptions{Page: in.Page, PerPage: in.PerPage},
	}
	if in.Search != "" {
		opt.Search = gitlab.Ptr(in.Search)
	}

	groups, resp, err := client.Groups.ListGroups(opt)
	if err != nil {
		return nil, nil, fmt.Errorf("그룹 목록을 조회할 수 없습니다: %w", err)
	}
	return groups, resp, nil
}

// CreateGroupInput describes a GitLab group to create.
type CreateGroupInput struct {
	Name        string
	Path        string
	Visibility  string
	Description string
	ParentGroup string // 비어 있으면 최상위 그룹으로 생성
}

// CreateGroup creates a new GitLab group (or subgroup, if in.ParentGroup
// is set).
func CreateGroup(client *gitlab.Client, in CreateGroupInput) (*gitlab.Group, error) {
	opt := &gitlab.CreateGroupOptions{
		Name: gitlab.Ptr(in.Name),
		Path: gitlab.Ptr(in.Path),
	}
	if in.Visibility != "" {
		opt.Visibility = gitlab.Ptr(gitlab.VisibilityValue(in.Visibility))
	}
	if in.Description != "" {
		opt.Description = gitlab.Ptr(in.Description)
	}
	if in.ParentGroup != "" {
		parentID, err := resolveGroupID(client, in.ParentGroup)
		if err != nil {
			return nil, err
		}
		opt.ParentID = gitlab.Ptr(parentID)
	}

	group, _, err := client.Groups.CreateGroup(opt)
	if err != nil {
		return nil, fmt.Errorf("그룹을 생성할 수 없습니다: %w", err)
	}
	return group, nil
}

// UpdateGroupInput describes fields to change on an existing group. Only
// non-nil fields are sent to GitLab; nil fields leave the existing value
// untouched.
type UpdateGroupInput struct {
	Name        *string
	Path        *string
	Visibility  *string
	Description *string
}

// UpdateGroup updates the group identified by groupPath.
func UpdateGroup(client *gitlab.Client, groupPath string, in UpdateGroupInput) (*gitlab.Group, error) {
	opt := &gitlab.UpdateGroupOptions{}

	if in.Name != nil {
		opt.Name = gitlab.Ptr(*in.Name)
	}
	if in.Path != nil {
		opt.Path = gitlab.Ptr(*in.Path)
	}
	if in.Visibility != nil {
		opt.Visibility = gitlab.Ptr(gitlab.VisibilityValue(*in.Visibility))
	}
	if in.Description != nil {
		opt.Description = gitlab.Ptr(*in.Description)
	}

	group, _, err := client.Groups.UpdateGroup(groupPath, opt)
	if err != nil {
		return nil, fmt.Errorf("그룹을 수정할 수 없습니다 (%s): %w", groupPath, err)
	}
	return group, nil
}
