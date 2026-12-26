package appxml

import (
	"fmt"
	"strings"
	"time"
)

func waitLoadedTopicPage(tid, prevText string) (FullTopicCard, string, bool, error) {
	targetURL := fmt.Sprintf("https://rutracker.org/forum/viewtopic.php?t=%s", tid)
	if !navigateBrowserToURL(targetURL) || !sleepWithEsc(950*time.Millisecond) {
		return FullTopicCard{}, "", false, nil
	}
	var lastSnap string
	for deadline := time.Now().Add(3500 * time.Millisecond); time.Now().Before(deadline); {
		snap, ok := grabBrowserPageText()
		if !ok {
			return FullTopicCard{}, "", false, nil
		}
		if !strings.Contains(snap, "rutracker.org") {
			return FullTopicCard{}, "", false, fmt.Errorf("фокус не на браузере")
		}
		lastSnap = snap
		if snap != "" && snap != prevText {
			if card, okCard := parseTopicRawHTMLForID(snap, tid); okCard && card.ID == tid {
				return card, snap, true, nil
			}
		}
		if !sleepWithEsc(350 * time.Millisecond) {
			return FullTopicCard{}, "", false, nil
		}
	}
	return FullTopicCard{}, lastSnap, true, fmt.Errorf("не успела прогрузиться #%s", tid)
}
