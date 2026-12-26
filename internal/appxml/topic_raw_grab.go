package appxml

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func saveTopicErrorSample(rootDir, topicID, kind, reason, rawText string) {
	if !strings.Contains(rawText, "rutracker.org") {
		return
	}
	idx := loadForumDiffIndex(rootDir)
	idx[topicID] = ForumDiffIndexEntry{ID: topicID, Status: "err", Kind: kind, Title: reason, UpdatedAt: time.Now().Format("02.01.2006 15:04")}
	_ = saveForumDiffIndex(rootDir, idx)
	dir := filepath.Join(forumDiffRawDir(rootDir), "errors")
	_ = os.MkdirAll(dir, 0o750)
	dst := filepath.Join(dir, topicID+".txt")
	if _, err := os.Stat(dst); err != nil {
		_ = os.WriteFile(dst, []byte(fmt.Sprintf("TOPIC_ID: %s | REASON: %s\n====\n%s", topicID, reason, rawText)), 0o600)
	}
}

func saveTopicRawCardJSON(rootDir string, c FullTopicCard, kind string) error {
	dir := forumDiffRawDir(rootDir)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, c.ID+".json"), raw, 0o600); err != nil {
		return err
	}
	idx := loadForumDiffIndex(rootDir)
	idx[c.ID] = ForumDiffIndexEntry{ID: c.ID, Status: "ok", Kind: kind, Title: c.Title, UpdatedAt: time.Now().Format("02.01.2006 15:04")}
	return saveForumDiffIndex(rootDir, idx)
}

func collectDiffRawQueues(rootDir string) (orangeIDs, blueIDs, greenIDs []string, savedCount int) {
	idx, rawDir, cleaned := loadForumDiffIndex(rootDir), forumDiffRawDir(rootDir), false
	for k, ent := range idx {
		if ent.Status == "err" {
			if _, err := os.Stat(filepath.Join(rawDir, "errors", ent.ID+".txt")); err != nil {
				delete(idx, k)
				cleaned = true
				continue
			}
		}
		if ent.Status == "ok" || ent.Status == "closed" {
			if fc, ok := readTopicBucketCard(rootDir, k); ok && fc.ID != "" && fc.ID != k {
				delete(idx, k)
				cleaned = true
				continue
			}
			savedCount++
		}
	}
	if cleaned {
		_ = saveForumDiffIndex(rootDir, idx)
	}
	all, _, _ := getCachedForumCards(rootDir)
	scope, scopes, _ := loadForumDiffScope(rootDir)
	xmlMap := buildXMLBranchForumIDMap(rootDir)
	seen := make(map[string]bool, len(all))
	for _, r := range resolveUnmatchedForumCards(all, xmlMap) {
		idStr := strconv.Itoa(r.ID)
		if seen[idStr] || strings.TrimSpace(r.Size) == "" || idx[idStr].Status != "" || !rowMatchesForumDiffScope(r, scope, xmlMap) {
			continue
		}
		seen[idStr] = true
		if _, err := os.Stat(filepath.Join(rawDir, idStr+".json")); err == nil {
			continue
		}
		if r.Source == "forum" {
			orangeIDs = append(orangeIDs, idStr)
		} else if r.InfoOld {
			blueIDs = append(blueIDs, idStr)
		}
	}
	greenIDs = collectScopedXMLGreenIDs(rootDir, scopes, idx, rawDir, seen)
	return orangeIDs, blueIDs, greenIDs, savedCount
}

func grabRawTopicBatch(rootDir string, queue []string, limit int, kindLabel string) (saved, errCnt int, stopped bool) {
	if limit <= 0 || limit > len(queue) {
		limit = len(queue)
	}
	kindCode := "new"
	if strings.Contains(strings.ToLower(kindLabel), "син") {
		kindCode = "old"
	} else if strings.Contains(strings.ToLower(kindLabel), "всё") {
		kindCode = "xml"
	}
	cur, prevSnap, errStart := append([]string(nil), queue[:limit]...), ReadWindowsClipboardText(), time.Time{}
	for pass := 1; pass <= 3 && len(cur) > 0; pass++ {
		var missed []string
		for i, tid := range cur {
			if isKeyDown(vkEscape) {
				return saved, errCnt, true
			}
			fmt.Printf("  [Круг %d/3 | %d/%d] %s #%s -> захват...\n", pass, i+1, len(cur), kindLabel, tid)
			card, snap, keep, err := waitLoadedTopicPage(tid, prevSnap)
			if !keep {
				if err != nil {
					fmt.Printf("  [!] %v — стоп, #%s не заблокирован!\n", err, tid)
				}
				return saved, errCnt, true
			}
			if err != nil {
				if errStart.IsZero() {
					errStart = time.Now()
				} else if time.Since(errStart) > time.Minute {
					fmt.Println("  [!] Ошибки идут подряд более 1 минуты — авто-остановка прогона.")
					return saved, errCnt, true
				}
				missed = append(missed, tid)
				if pass == 3 {
					errCnt++
					saveTopicErrorSample(rootDir, tid, kindCode, err.Error(), snap)
				}
				continue
			}
			errStart, prevSnap = time.Time{}, snap
			if saveTopicRawCardJSON(rootDir, card, kindCode) == nil {
				saved++
				fmt.Printf("  [Круг %d/3 | %d/%d] ✔ #%s (%s) [%s]\n", pass, i+1, len(cur), tid, card.Title, card.Size)
			}
		}
		cur = missed
	}
	return saved, errCnt, false
}
