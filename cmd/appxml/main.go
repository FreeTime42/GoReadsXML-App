// Command appxml starts the GoReadsXML local web application server.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"goreadsxml/internal/appxml"
)

func ensureInGoReadsXMLBin(ctx context.Context) {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	exeDir := filepath.Dir(exePath)
	parentDir := filepath.Dir(exeDir)

	if strings.EqualFold(filepath.Base(exeDir), "bin") && strings.EqualFold(filepath.Base(parentDir), "GoReadsXML") {
		_ = os.Chdir(parentDir)
		return
	}

	var targetRoot string
	if strings.EqualFold(filepath.Base(exeDir), "GoReadsXML") {
		targetRoot = exeDir
	} else {
		targetRoot = filepath.Join(exeDir, "GoReadsXML")
	}
	targetBin := filepath.Join(targetRoot, "bin")
	if err := os.MkdirAll(targetBin, 0o750); err != nil {
		return
	}

	binName := "appxml.exe"
	if runtime.GOOS != "windows" {
		binName = "appxml"
	}
	targetExe := filepath.Join(targetBin, binName)
	if !strings.EqualFold(filepath.Clean(exePath), filepath.Clean(targetExe)) {
		_ = os.Remove(targetExe)
		movedDirectly := os.Rename(exePath, targetExe) == nil
		if !movedDirectly {
			if err := copySelfBinary(exePath, targetExe); err != nil {
				return
			}
		}
		createRootShortcut(ctx, targetRoot, targetExe)
		cmd := exec.CommandContext(ctx, targetExe) // #nosec G204
		cmd.Dir = targetRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			return
		}
		if !movedDirectly {
			scheduleSelfDelete(ctx, exePath)
		}
		os.Exit(0)
	}
}

func copySelfBinary(src, dst string) error {
	in, err := os.Open(src) // #nosec G304
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func createRootShortcut(ctx context.Context, rootDir, targetExe string) {
	if runtime.GOOS != "windows" {
		return
	}
	lnkPath := filepath.Join(rootDir, "GoReadsXML.lnk")
	esc := func(s string) string { return strings.ReplaceAll(s, `'`, `''`) }
	ps := fmt.Sprintf(
		`Set-Variable -Name s -Value ((New-Object -ComObject WScript.Shell).CreateShortcut('%s')); (Get-Variable -Name s -ValueOnly).TargetPath='%s'; (Get-Variable -Name s -ValueOnly).WorkingDirectory='%s'; (Get-Variable -Name s -ValueOnly).IconLocation='%s,0'; (Get-Variable -Name s -ValueOnly).Save()`,
		esc(lnkPath), esc(targetExe), esc(rootDir), esc(targetExe),
	)
	c := exec.CommandContext(ctx, "powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps) // #nosec G204
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = c.Run()
}

func scheduleSelfDelete(ctx context.Context, oldPath string) {
	if runtime.GOOS != "windows" {
		_ = os.Remove(oldPath)
		return
	}
	cmdLine := fmt.Sprintf(`ping 127.0.0.1 -n 2 > nul & del /F /Q "%s"`, oldPath)
	c := exec.CommandContext(ctx, "cmd", "/C", cmdLine) // #nosec G204
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = c.Start()
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ensureInGoReadsXMLBin(ctx)

	addr := "auto"
	if len(os.Args) > 1 && os.Args[1] != "" {
		addr = os.Args[1]
	}
	err := appxml.Run(ctx, addr, "0.1.0")
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "appxml error: %v\n", err)
		os.Exit(1)
	}
}
