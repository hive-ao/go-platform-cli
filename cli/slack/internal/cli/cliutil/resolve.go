// @author Seok Kyun. Choi.
// @since 2026-11-05
package cliutil

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	api "github.com/hive-ao/go-integrations-sdk/pkg/slack"
)

var channelIDPattern = regexp.MustCompile(`^[CGD][A-Z0-9]{8,}$`)

// maxCandidates caps the similar-name hints in a "channel not found" error.
const maxCandidates = 5

type channelLister interface {
	ListChannels(types []string) ([]api.Channel, error)
}

// ResolveChannel turns a channel argument into a channel ID. Values shaped
// like a Slack ID (C/G/D + uppercase alphanumerics) pass through untouched;
// anything else is a channel name ("#" optional) matched exactly against
// conversations.list. When nothing matches, the error lists channels whose
// name contains the argument.
func ResolveChannel(client channelLister, arg string) (string, error) {
	arg = strings.TrimSpace(arg)
	if channelIDPattern.MatchString(arg) {
		return arg, nil
	}

	name := strings.TrimPrefix(arg, "#")
	channels, err := client.ListChannels(nil)
	if err != nil {
		return "", err
	}

	var candidates []string
	for _, c := range channels {
		if c.Name == name {
			return c.ID, nil
		}
		if name != "" && strings.Contains(c.Name, name) && len(candidates) < maxCandidates {
			candidates = append(candidates, c.Name)
		}
	}

	if len(candidates) > 0 {
		return "", fmt.Errorf("%w: %q — 비슷한 채널: %s", api.ErrChannelNotFound, name, strings.Join(candidates, ", "))
	}
	return "", fmt.Errorf("%w: %q", api.ErrChannelNotFound, name)
}

// HintNotInChannel rewrites Slack's bare "not_in_channel" error into an
// actionable message; other errors pass through. The CLI never joins a
// channel on its own — that is a visible action in the workspace.
func HintNotInChannel(err error) error {
	if err == nil || !strings.Contains(err.Error(), "not_in_channel") {
		return err
	}
	return errors.New("봇이 이 채널의 멤버가 아니라 읽을 수 없습니다 — 채널에 봇을 초대하세요 (/invite @봇이름): " + err.Error())
}
