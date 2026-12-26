package appxml

import (
	"context"
	"crypto/sha1" // #nosec G505
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

// Forum2In1Outcome holds combined textdata + games_forum.db result for one clipboard page.
type Forum2In1Outcome struct {
	Save      ForumSaveResult
	DBTouched bool
	DBAdded   int
	DBUpdated int
	DBTotal   int
}

// LaunchForumGrabBinary opens a separate cmd console window running bin/forumgrab.exe.
func LaunchForumGrabBinary(ctx context.Context, rootDir string, updateMode bool) error {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		absRoot = rootDir
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	binPath := filepath.Join(absRoot, "bin", "forumgrab"+ext)
	if _, stErr := os.Stat(binPath); stErr != nil {
		return fmt.Errorf("консольный бинарник %s не найден", binPath)
	}
	arg := ""
	if updateMode {
		arg = " --update"
	}
	bgCtx := context.WithoutCancel(ctx)
	if runtime.GOOS == "windows" {
		cmd := exec.CommandContext(bgCtx, "cmd.exe")
		cmd.Dir = absRoot
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: `cmd.exe /c start "GoReadsXML Grabber" "` + binPath + `"` + arg,
		}
		return cmd.Start()
	}
	cmd := exec.CommandContext(bgCtx, binPath) // #nosec G204
	cmd.Dir = absRoot
	return cmd.Start()
}

// ProcessForumClipboard2In1 saves the raw HTML source page to textdata and records metadata for batch reconciliation by Slot 5.
func ProcessForumClipboard2In1(rootDir, rawText string) (Forum2In1Outcome, error) {
	saveRes, err := SaveForumPageText(rootDir, rawText)
	if err != nil {
		return Forum2In1Outcome{}, err
	}
	parts := strings.Split(saveRes.BranchRel, " > ")
	safeParts := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			safeParts = append(safeParts, sanitizeSliceName(t))
		}
	}
	relPath := filepath.ToSlash(filepath.Join(append(safeParts, fmt.Sprintf("%04d.txt", saveRes.PageNum))...))
	sum := sha1.Sum([]byte(strings.ReplaceAll(rawText, "\r\n", "\n"))) // #nosec G401
	added, updated, total := RecordForumGrabMeta(rootDir, relPath, hex.EncodeToString(sum[:]))
	return Forum2In1Outcome{
		Save:      saveRes,
		DBTouched: true,
		DBAdded:   added,
		DBUpdated: updated,
		DBTotal:   total,
	}, nil
}
