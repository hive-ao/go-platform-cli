// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"
	"net/http"

	"github.com/xanzy/go-gitlab"
)

// ProtectedBranchInput describes a branch protection rule. Push/Merge are
// one of no_one|developer|maintainer|owner.
type ProtectedBranchInput struct {
	Name           string
	Push           string
	Merge          string
	AllowForcePush bool
}

// ApplyProtectedBranches applies branch protection rules to projectID.
// Branches whose existing protection already matches the desired settings
// are left untouched; changed ones are unprotected and re-protected, since
// GitLab requires that to change access levels.
func ApplyProtectedBranches(client *gitlab.Client, projectID int, branches []ProtectedBranchInput) error {
	for _, pb := range branches {
		existing, resp, _ := client.ProtectedBranches.GetProtectedBranch(projectID, pb.Name)
		if resp != nil && resp.StatusCode == http.StatusOK && existing != nil {
			if protectedBranchMatches(existing, pb) {
				continue
			}
			if _, err := client.ProtectedBranches.UnprotectRepositoryBranches(projectID, pb.Name); err != nil {
				return fmt.Errorf("브랜치 보호를 해제할 수 없습니다 (%s): %w", pb.Name, err)
			}
		}

		pushLevel := accessLevelValue(pb.Push)
		mergeLevel := accessLevelValue(pb.Merge)
		opt := &gitlab.ProtectRepositoryBranchesOptions{
			Name:             gitlab.Ptr(pb.Name),
			PushAccessLevel:  &pushLevel,
			MergeAccessLevel: &mergeLevel,
			AllowForcePush:   gitlab.Ptr(pb.AllowForcePush),
		}
		if _, _, err := client.ProtectedBranches.ProtectRepositoryBranches(projectID, opt); err != nil {
			return fmt.Errorf("브랜치 보호를 적용할 수 없습니다 (%s): %w", pb.Name, err)
		}
	}
	return nil
}

// protectedBranchMatches reports whether existing already reflects pb.
//
// GitLab returns an empty PushAccessLevels array when push is "no_one"
// (access level 0), so that case is handled separately instead of
// indexing [0].
func protectedBranchMatches(existing *gitlab.ProtectedBranch, pb ProtectedBranchInput) bool {
	if existing.AllowForcePush != pb.AllowForcePush {
		return false
	}

	wantPush := accessLevelValue(pb.Push)
	if wantPush == gitlab.NoPermissions {
		for _, al := range existing.PushAccessLevels {
			if al.AccessLevel != gitlab.NoPermissions {
				return false
			}
		}
	} else if len(existing.PushAccessLevels) == 0 || existing.PushAccessLevels[0].AccessLevel != wantPush {
		return false
	}

	wantMerge := accessLevelValue(pb.Merge)
	if len(existing.MergeAccessLevels) == 0 || existing.MergeAccessLevels[0].AccessLevel != wantMerge {
		return false
	}
	return true
}

// accessLevelValue maps a config string to a GitLab AccessLevelValue,
// defaulting to Developer for unrecognized values.
func accessLevelValue(s string) gitlab.AccessLevelValue {
	switch s {
	case "no_one":
		return gitlab.NoPermissions
	case "maintainer":
		return gitlab.MaintainerPermissions
	case "owner":
		return gitlab.OwnerPermissions
	default:
		return gitlab.DeveloperPermissions
	}
}
