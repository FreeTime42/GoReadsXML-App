package appxml

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ForumDiffIndexEntry tracks status and metadata for a scraped topic card.
type ForumDiffIndexEntry struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Kind      string `json:"kind"`
	Title     string `json:"title,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

func forumDiffRootDir(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "forum_diff")
}

func forumDiffDBDir(rootDir string) string {
	return filepath.Join(forumDiffRootDir(rootDir), "db")
}

func forumDiffRawDir(rootDir string) string {
	return filepath.Join(forumDiffRootDir(rootDir), "raw")
}

func forumDiffIndexPath(rootDir string) string {
	return filepath.Join(forumDiffDBDir(rootDir), "index.json")
}

func topicBucketCardPath(rootDir, topicID string) string {
	idNum, err := strconv.Atoi(strings.TrimSpace(topicID))
	if err != nil || idNum <= 0 {
		return ""
	}
	return filepath.Join(forumDiffDBDir(rootDir), strconv.Itoa(idNum/10000), strconv.Itoa(idNum)+".json")
}

func writeTopicBucketCard(rootDir string, fc FullTopicCard) error {
	dst := topicBucketCardPath(rootDir, fc.ID)
	if dst == "" {
		return os.ErrInvalid
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o600)
}

func readTopicBucketCard(rootDir, topicID string) (FullTopicCard, bool) {
	p := topicBucketCardPath(rootDir, topicID)
	if p == "" {
		return FullTopicCard{}, false
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return FullTopicCard{}, false
	}
	var fc FullTopicCard
	if json.Unmarshal(raw, &fc) != nil || fc.ID == "" {
		return FullTopicCard{}, false
	}
	return fc, true
}

func migrateLegacyBatchesToBucketFiles(rootDir string) {
	dbDir := forumDiffDBDir(rootDir)
	files, _ := filepath.Glob(filepath.Join(dbDir, "batch_*.jsonl"))
	for _, fp := range files {
		raw, err := os.ReadFile(fp)
		if err != nil {
			continue
		}
		for _, line := range bytes.Split(raw, []byte{'\n'}) {
			if len(line) == 0 {
				continue
			}
			var fc FullTopicCard
			if json.Unmarshal(line, &fc) == nil && fc.ID != "" {
				if _, stErr := os.Stat(topicBucketCardPath(rootDir, fc.ID)); stErr != nil {
					_ = writeTopicBucketCard(rootDir, fc)
				}
			}
		}
		_ = os.Remove(fp)
	}
}

func loadForumDiffIndex(rootDir string) map[string]ForumDiffIndexEntry {
	out := make(map[string]ForumDiffIndexEntry)
	raw, err := os.ReadFile(forumDiffIndexPath(rootDir))
	if err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func saveForumDiffIndex(rootDir string, idx map[string]ForumDiffIndexEntry) error {
	if err := os.MkdirAll(forumDiffDBDir(rootDir), 0o750); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(forumDiffIndexPath(rootDir), raw, 0o600)
}

func readCardFromDiffIndex(rootDir, key string) (TorrentInfoCard, bool) {
	if fc, ok := readTopicBucketCard(rootDir, key); ok {
		return fullCardToInfoCard(fc), true
	}
	return TorrentInfoCard{}, false
}
