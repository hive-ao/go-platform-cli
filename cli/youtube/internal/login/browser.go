// @author Seok Kyun. Choi.
// @since 2026-10-09
package login

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenBrowser opens url in the default browser (macOS open, Linux xdg-open,
// Windows rundll32).
var OpenBrowser = func(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		return fmt.Errorf("지원하지 않는 OS입니다: %s", runtime.GOOS)
	}
	return cmd.Start()
}
