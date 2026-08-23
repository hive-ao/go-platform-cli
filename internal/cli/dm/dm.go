// @author Seok Kyun. Choi.
// @since 2026-08-23
package dm

import "github.com/spf13/cobra"

// NewCommand returns the `dm` command with its send subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dm",
		Short: "Slack 다이렉트 메시지를 전송한다",
	}

	cmd.AddCommand(newSendCmd())

	return cmd
}

// sentResult is the human/JSON/YAML view of a send result — just the
// message timestamp.
type sentResult struct {
	Timestamp string `json:"timestamp" yaml:"timestamp"`
}
