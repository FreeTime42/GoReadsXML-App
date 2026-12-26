package appxml

import (
	"bufio"
	"os"
	"time"
)

// RunForumGrabConsole runs the keyboard-driven console grabber with dedicated modules + Ctrl shortcuts.
func RunForumGrabConsole(updateMode bool) {
	EnableConsoleColors()
	_ = updateMode
	root := resolveProjectRoot()
	initConsoleDashboard(root)

	stopCh := make(chan struct{})
	go func() {
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		close(stopCh)
	}()

	prevLeft := isKeyDown(vkLeft) || isKeyDown(vkKeyA)
	prevRight := isKeyDown(vkRight) || isKeyDown(vkKeyD)
	prevDown := isKeyDown(vkDown) || isKeyDown(vkKeyS)
	prevCtrlLeft := isKeyDown(vkControl) && isKeyDown(vkLeft)
	prevCtrlRight := isKeyDown(vkControl) && isKeyDown(vkRight)
	prevCtrlDown := isKeyDown(vkControl) && isKeyDown(vkDown)
	prevCtrlUp := isKeyDown(vkControl) && (isKeyDown(vkUp) || isKeyDown(vkKeyW))
	var stats forumSessionStats

	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			ctrlDown := isKeyDown(vkControl)
			altDown := isKeyDown(vkMenu)
			curCtrlLeft := ctrlDown && !altDown && isKeyDown(vkLeft)
			curCtrlRight := ctrlDown && !altDown && isKeyDown(vkRight)
			curCtrlDown := ctrlDown && !altDown && isKeyDown(vkDown)
			curCtrlUp := ctrlDown && !altDown && (isKeyDown(vkUp) || isKeyDown(vkKeyW))

			if curCtrlLeft && !prevCtrlLeft {
				_ = runForumModuleSweep(root, -1, &stats)
				waitEscRelease()
				prevCtrlLeft, prevCtrlRight, prevCtrlDown, prevCtrlUp = false, false, false, false
				prevLeft, prevRight = false, false
				continue
			}
			if curCtrlRight && !prevCtrlRight {
				_ = runForumModuleSweep(root, 1, &stats)
				waitEscRelease()
				prevCtrlLeft, prevCtrlRight, prevCtrlDown, prevCtrlUp = false, false, false, false
				prevLeft, prevRight = false, false
				continue
			}
			if curCtrlDown && !prevCtrlDown {
				_ = runForumModuleFirstPages(root, 3, &stats)
				waitEscRelease()
				prevCtrlLeft, prevCtrlRight, prevCtrlDown, prevCtrlUp = false, false, false, false
				prevDown = false
				continue
			}
			if curCtrlUp && !prevCtrlUp {
				_ = runForumModuleQueue(root, &stats)
				waitEscRelease()
				prevCtrlLeft, prevCtrlRight, prevCtrlDown, prevCtrlUp = false, false, false, false
				continue
			}

			if hasCtrlOrAltModifier() {
				prevCtrlLeft = curCtrlLeft
				prevCtrlRight = curCtrlRight
				prevCtrlDown = curCtrlDown
				prevCtrlUp = curCtrlUp
				prevLeft = isKeyDown(vkLeft) || isKeyDown(vkKeyA)
				prevRight = isKeyDown(vkRight) || isKeyDown(vkKeyD)
				prevDown = isKeyDown(vkDown) || isKeyDown(vkKeyS)
				continue
			}

			curLeft := isKeyDown(vkLeft) || isKeyDown(vkKeyA)
			curRight := isKeyDown(vkRight) || isKeyDown(vkKeyD)
			curDown := isKeyDown(vkDown) || isKeyDown(vkKeyS)

			switch {
			case curLeft && !prevLeft:
				_ = runForumModulePrev(root, &stats)
				waitEscRelease()
			case curRight && !prevRight:
				_ = runForumModuleNext(root, &stats)
				waitEscRelease()
			case curDown && !prevDown:
				_ = runForumModuleFirstPages(root, 1, &stats)
				waitEscRelease()
			}

			prevCtrlLeft, prevCtrlRight, prevCtrlDown, prevCtrlUp = false, false, false, false
			prevLeft = isKeyDown(vkLeft) || isKeyDown(vkKeyA)
			prevRight = isKeyDown(vkRight) || isKeyDown(vkKeyD)
			prevDown = isKeyDown(vkDown) || isKeyDown(vkKeyS)
		}
	}
}
