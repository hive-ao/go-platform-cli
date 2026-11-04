// @author Seok Kyun. Choi.
// @since 2026-10-26
package project

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
)

// newTriggerCmd returns the `trigger` command with its list/create
// subcommands. Editing and deleting triggers are intentionally absent.
func newTriggerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "프로젝트 파이프라인 트리거 토큰을 조회·생성한다",
	}

	cmd.AddCommand(newTriggerListCmd(), newTriggerCreateCmd())

	return cmd
}

// triggerResult is the human/JSON/YAML view of a trigger token. Token holds
// the masked value (last 4 characters) except for `create` without --out in
// human mode; TokenFile is set when the token was written to --out.
type triggerResult struct {
	ID          int    `json:"id" yaml:"id"`
	Description string `json:"description" yaml:"description"`
	Owner       string `json:"owner,omitempty" yaml:"owner,omitempty"`
	LastUsed    string `json:"last_used,omitempty" yaml:"last_used,omitempty"`
	Token       string `json:"token,omitempty" yaml:"token,omitempty"`
	TokenFile   string `json:"token_file,omitempty" yaml:"token_file,omitempty"`
}

// String renders triggerResult for human-mode output (used via fmt's %v).
func (r triggerResult) String() string {
	s := fmt.Sprintf("ID:          %d\nDescription: %s", r.ID, r.Description)
	if r.Token != "" {
		s += "\nToken:       " + r.Token
	}
	if r.TokenFile != "" {
		s += "\nToken File:  " + r.TokenFile
	}
	return s
}

// maskToken keeps only the last 4 characters of a trigger token.
func maskToken(token string) string {
	if len(token) <= 4 {
		return "****"
	}
	return "****" + token[len(token)-4:]
}

func newTriggerResult(t *gitlab.PipelineTrigger) triggerResult {
	r := triggerResult{ID: t.ID, Description: t.Description, Token: maskToken(t.Token)}
	if t.Owner != nil {
		r.Owner = t.Owner.Username
	}
	if t.LastUsed != nil {
		r.LastUsed = t.LastUsed.Format(time.RFC3339)
	}
	return r
}

// triggerListResult implements output.Tabler for human-mode rendering.
type triggerListResult []triggerResult

// Header implements output.Tabler.
func (l triggerListResult) Header() []string {
	return []string{"ID", "DESCRIPTION", "OWNER", "TOKEN", "LAST USED"}
}

// Rows implements output.Tabler.
func (l triggerListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprint(r.ID), r.Description, r.Owner, r.Token, r.LastUsed}
	}
	return rows
}

func newTriggerListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <group/project>",
		Short: "프로젝트의 트리거 토큰 목록을 조회한다 (토큰은 뒤 4자리만)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			triggers, _, err := client.PipelineTriggers.ListPipelineTriggers(args[0], &gitlab.ListPipelineTriggersOptions{PerPage: 100})
			if err != nil {
				return err
			}
			out := make(triggerListResult, len(triggers))
			for i, t := range triggers {
				out[i] = newTriggerResult(t)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, out, nil)
		},
	}
}

func newTriggerCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <group/project>",
		Short: "트리거 토큰을 만든다 (--out 파일에 0600으로 저장하면 출력에 토큰이 나오지 않는다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			f := cmd.Flags()
			description, _ := f.GetString("description")
			outPath, _ := f.GetString("out")

			if outPath == "" && cfg.Agent.Enabled {
				return fmt.Errorf("에이전트 모드에서는 --out <파일>이 필요합니다 (토큰이 출력에 남지 않게 파일로만 받습니다)")
			}
			if outPath != "" {
				if _, err := os.Lstat(outPath); err == nil {
					return fmt.Errorf("--out 파일이 이미 있습니다 (덮어쓰지 않습니다): %s", outPath)
				} else if !errors.Is(err, os.ErrNotExist) {
					return err
				}
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			t, _, err := client.PipelineTriggers.AddPipelineTrigger(args[0], &gitlab.AddPipelineTriggerOptions{Description: &description})
			if err != nil {
				return err
			}

			res := newTriggerResult(t)
			if outPath == "" {
				res.Token = t.Token
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
			}

			if err := writeSecretFile(outPath, t.Token); err != nil {
				return fmt.Errorf("트리거 %d를 만들었지만 토큰을 파일에 쓰지 못했습니다: %w", t.ID, err)
			}
			res.Token = ""
			res.TokenFile = outPath
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}

	cmd.Flags().String("description", "", "트리거 설명")
	cmd.Flags().String("out", "", "토큰을 저장할 파일 (0600, 이미 있으면 거부). 에이전트 모드에서는 필수")
	_ = cmd.MarkFlagRequired("description")

	return cmd
}

// writeSecretFile creates path with mode 0600 and refuses to overwrite.
func writeSecretFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
