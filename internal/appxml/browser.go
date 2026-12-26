// Package appxml implements the core HTTP server, UI assets, and XML processing for GoReadsXML.
package appxml

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

// OpenBrowser opens the target URL in the default desktop browser.
func OpenBrowser(ctx context.Context, targetURL string) {
	go func() {
		time.Sleep(250 * time.Millisecond)
		cmdCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			cmd = exec.CommandContext(cmdCtx, "powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", "Start-Process", targetURL)
		case "darwin":
			cmd = exec.CommandContext(cmdCtx, "open", targetURL)
		default:
			cmd = exec.CommandContext(cmdCtx, "xdg-open", targetURL)
		}
		if err := cmd.Run(); err != nil {
			fmt.Printf("browser open error: %v\n", err)
			return
		}
		fmt.Printf("browser opened: %s\n", targetURL)
	}()
}
