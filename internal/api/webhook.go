// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"

	"github.com/xanzy/go-gitlab"
)

// WebhookInput describes a GitLab project webhook to register.
type WebhookInput struct {
	URL                    string
	SecretToken            string
	SSLVerify              bool
	PushEventsBranchFilter string
	Events                 WebhookEventsInput
}

// WebhookEventsInput lists the event types that trigger a webhook.
type WebhookEventsInput struct {
	Push                  bool
	TagPush               bool
	Comments              bool
	ConfidentialComments  bool
	WorkItems             bool
	ConfidentialWorkItems bool
	MergeRequests         bool
	Job                   bool
	Pipeline              bool
	WikiPage              bool
	Deployment            bool
	Releases              bool
	ResourceAccessToken   bool
}

// ApplyWebhooks registers webhooks on projectID that do not already exist,
// matched by URL. Existing webhooks are left untouched (no update support).
func ApplyWebhooks(client *gitlab.Client, projectID int, hooks []WebhookInput) error {
	existing, _, err := client.Projects.ListProjectHooks(projectID, nil)
	if err != nil {
		return fmt.Errorf("webhook 목록을 조회할 수 없습니다: %w", err)
	}

	existingURLs := make(map[string]bool, len(existing))
	for _, h := range existing {
		existingURLs[h.URL] = true
	}

	for _, h := range hooks {
		if existingURLs[h.URL] {
			continue
		}

		opt := &gitlab.AddProjectHookOptions{
			URL:                       gitlab.Ptr(h.URL),
			EnableSSLVerification:     gitlab.Ptr(h.SSLVerify),
			PushEvents:                gitlab.Ptr(h.Events.Push),
			TagPushEvents:             gitlab.Ptr(h.Events.TagPush),
			NoteEvents:                gitlab.Ptr(h.Events.Comments),
			ConfidentialNoteEvents:    gitlab.Ptr(h.Events.ConfidentialComments),
			IssuesEvents:              gitlab.Ptr(h.Events.WorkItems),
			ConfidentialIssuesEvents:  gitlab.Ptr(h.Events.ConfidentialWorkItems),
			MergeRequestsEvents:       gitlab.Ptr(h.Events.MergeRequests),
			JobEvents:                 gitlab.Ptr(h.Events.Job),
			PipelineEvents:            gitlab.Ptr(h.Events.Pipeline),
			WikiPageEvents:            gitlab.Ptr(h.Events.WikiPage),
			DeploymentEvents:          gitlab.Ptr(h.Events.Deployment),
			ReleasesEvents:            gitlab.Ptr(h.Events.Releases),
			ResourceAccessTokenEvents: gitlab.Ptr(h.Events.ResourceAccessToken),
		}
		if h.SecretToken != "" {
			opt.Token = gitlab.Ptr(h.SecretToken)
		}
		if h.PushEventsBranchFilter != "" {
			opt.PushEventsBranchFilter = gitlab.Ptr(h.PushEventsBranchFilter)
		}

		if _, _, err := client.Projects.AddProjectHook(projectID, opt); err != nil {
			return fmt.Errorf("webhook을 등록할 수 없습니다 (%s): %w", h.URL, err)
		}
	}
	return nil
}
