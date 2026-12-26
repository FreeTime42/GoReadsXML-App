package appxml

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

// OpenLocalTargetFolder opens the folder for archive, index, info, textdata, forumdb, or steam in the OS file manager.
func OpenLocalTargetFolder(ctx context.Context, rootDir, target string) error {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		absRoot = rootDir
	}
	localDir := filepath.Join(absRoot, "local_data")
	xmlDir := filepath.Join(localDir, "xml")
	_ = os.MkdirAll(xmlDir, 0o750)

	dirToOpen := xmlDir
	selectFile := ""
	switch target {
	case "index":
		slicesDir := filepath.Join(xmlDir, "slices")
		if fileExists(slicesDir) {
			dirToOpen = slicesDir
		} else if f := filepath.Join(xmlDir, "full_index.tsv"); fileExists(f) {
			selectFile = f
		}
	case "info":
		dirToOpen = filepath.Join(xmlDir, "archives")
		_ = os.MkdirAll(dirToOpen, 0o750)
	case "textdata":
		dirToOpen = filepath.Join(localDir, "textdata")
		_ = os.MkdirAll(dirToOpen, 0o750)
	case "forumdb":
		dirToOpen = localDir
		if f := filepath.Join(localDir, "games_forum.db"); fileExists(f) {
			selectFile = f
		}
	case "steam":
		dirToOpen = filepath.Join(localDir, "data")
		_ = os.MkdirAll(dirToOpen, 0o750)
		if f := filepath.Join(dirToOpen, "steam_clean.json"); fileExists(f) {
			selectFile = f
		}
	default:
		if arc := InspectPrimaryArchive(absRoot); arc.Ready && arc.RelPath != "" {
			selectFile = filepath.Join(absRoot, filepath.FromSlash(arc.RelPath))
		}
	}

	bgCtx := context.WithoutCancel(ctx)
	if runtime.GOOS == "windows" {
		cmd := exec.CommandContext(bgCtx, "explorer.exe")
		if selectFile != "" {
			cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + selectFile + `"`}
		} else {
			cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + dirToOpen + `"`}
		}
		return cmd.Start()
	}
	return exec.CommandContext(bgCtx, "xdg-open", dirToOpen).Start()
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
