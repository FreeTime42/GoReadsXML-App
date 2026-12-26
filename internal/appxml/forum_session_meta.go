package appxml

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	forumMetaMu      sync.Mutex
	liveCardsCache   map[int]ForumGameRecord
	liveCardsRootDir string
)

const reconcileChunkSize = 10000

// ForumSessionMeta tracks pages touched by the console grabber and reconciliation stats against forum_cards.
type ForumSessionMeta struct {
	PendingSync    bool               `json:"pending_sync"`
	UpdatedAt      string             `json:"updated_at"`
	LastSyncAt     string             `json:"last_sync_at"`
	TouchedFiles   map[string]string  `json:"touched_files"`
	SyncedHashes   map[string]string  `json:"synced_hashes"`
	RecentRuns     []consoleRunRecord `json:"recent_runs"`
	LiveAdded      int                `json:"live_added"`
	LiveUpdated    int                `json:"live_updated"`
	BatchAdded     int                `json:"batch_added"`
	BatchUpdated   int                `json:"batch_updated"`
	BatchUnchanged int                `json:"batch_unchanged"`
	BatchRewritten bool               `json:"batch_rewritten"`
	LastAdded      int                `json:"last_added"`
	LastUpdated    int                `json:"last_updated"`
	LastUnchanged  int                `json:"last_unchanged"`
	LastRewritten  bool               `json:"last_rewritten"`
	LastSummaryMsg string             `json:"last_summary_msg"`
}

// SaveForumRecentRuns persists the last 3 console runs in forum_session_meta.json.
func SaveForumRecentRuns(rootDir string, runs []consoleRunRecord) {
	forumMetaMu.Lock()
	defer forumMetaMu.Unlock()
	meta := loadForumSessionMetaUnlocked(rootDir)
	if len(runs) > 3 {
		runs = runs[:3]
	}
	meta.RecentRuns = append([]consoleRunRecord(nil), runs...)
	saveForumSessionMetaUnlocked(rootDir, meta)
}

func forumSessionMetaPath(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "forum_session_meta.json")
}

// LoadForumSessionMeta reads local_data/forum_session_meta.json safely.
func LoadForumSessionMeta(rootDir string) ForumSessionMeta {
	forumMetaMu.Lock()
	defer forumMetaMu.Unlock()
	return loadForumSessionMetaUnlocked(rootDir)
}

func loadForumSessionMetaUnlocked(rootDir string) ForumSessionMeta {
	meta := ForumSessionMeta{
		TouchedFiles: make(map[string]string),
		SyncedHashes: make(map[string]string),
	}
	raw, err := os.ReadFile(forumSessionMetaPath(rootDir))
	if err != nil {
		return meta
	}
	_ = json.Unmarshal(raw, &meta)
	if meta.TouchedFiles == nil {
		meta.TouchedFiles = make(map[string]string)
	}
	if meta.SyncedHashes == nil {
		meta.SyncedHashes = make(map[string]string)
	}
	return meta
}

func saveForumSessionMetaUnlocked(rootDir string, meta ForumSessionMeta) {
	p := forumSessionMetaPath(rootDir)
	_ = os.MkdirAll(filepath.Dir(p), 0o750)
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return
	}
	tmp := p + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		if os.Rename(tmp, p) != nil {
			_ = os.Remove(tmp)
		}
	}
}

// RecordForumGrabMeta marks a saved textdata page in forum_session_meta.json and computes live added/updated counts in memory.
func RecordForumGrabMeta(rootDir, relFile, contentHash string) (int, int, int) {
	forumMetaMu.Lock()
	defer forumMetaMu.Unlock()

	meta := loadForumSessionMetaUnlocked(rootDir)
	normRel := filepath.ToSlash(strings.TrimSpace(relFile))
	if normRel == "" {
		return 0, 0, len(liveCardsCache)
	}
	if !meta.PendingSync {
		meta.LiveAdded = 0
		meta.LiveUpdated = 0
	}
	if liveCardsCache == nil || liveCardsRootDir != rootDir {
		liveCardsCache = loadExistingForumCards(forumCardsDir(rootDir))
		liveCardsRootDir = rootDir
	}

	added := 0
	updated := 0
	fullPath := filepath.Join(rootDir, "local_data", "textdata", filepath.FromSlash(normRel))
	if _, err := os.Stat(fullPath); err == nil {
		branchDir := filepath.Dir(normRel)
		branch := ""
		if branchDir != "." && branchDir != "" {
			branch = strings.ReplaceAll(branchDir, "/", " > ")
		}
		for _, rec := range parseTopicsFromFile(fullPath, branch) {
			if rec.ID <= 0 {
				continue
			}
			if prev, exists := liveCardsCache[rec.ID]; exists {
				merged := updateForumCardRecord(prev, rec)
				if merged != prev {
					liveCardsCache[rec.ID] = merged
					updated++
				}
			} else {
				liveCardsCache[rec.ID] = rec
				added++
			}
		}
	}

	meta.LiveAdded += added
	meta.LiveUpdated += updated
	meta.TouchedFiles[normRel] = contentHash
	meta.PendingSync = true
	meta.UpdatedAt = time.Now().Format("02.01.2006 15:04:05")
	saveForumSessionMetaUnlocked(rootDir, meta)
	return added, updated, len(liveCardsCache)
}

// ReconcileForumSessionMeta compares pending metadata AND existing IDs in local_data/forum_cards,
// rewriting only dirty buckets when new IDs or changed card fields are actually found.
func ReconcileForumSessionMeta(rootDir string, forceAll bool) ForumSessionMeta {
	forumMetaMu.Lock()
	defer forumMetaMu.Unlock()

	meta := loadForumSessionMetaUnlocked(rootDir)
	if !forceAll && !meta.PendingSync && len(meta.TouchedFiles) == 0 {
		return meta
	}

	textRoot := filepath.Join(rootDir, "local_data", "textdata")
	baseDir := forumCardsDir(rootDir)
	cardsByID := loadExistingForumCards(baseDir)

	var targetFiles []string
	if forceAll || len(meta.TouchedFiles) == 0 {
		_ = filepath.WalkDir(textRoot, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
				if rel, rErr := filepath.Rel(textRoot, p); rErr == nil {
					targetFiles = append(targetFiles, filepath.ToSlash(rel))
				}
			}
			return nil
		})
	} else {
		for rel, h := range meta.TouchedFiles {
			if prevH, ok := meta.SyncedHashes[rel]; ok && prevH == h && len(cardsByID) > 0 {
				delete(meta.TouchedFiles, rel)
				continue
			}
			targetFiles = append(targetFiles, rel)
		}
		sort.Strings(targetFiles)
		if len(targetFiles) > reconcileChunkSize {
			targetFiles = targetFiles[:reconcileChunkSize]
		}
	}

	dirtyPrefixes := make(map[string]bool)
	seenNewIDs := make(map[int]bool)
	seenUpdIDs := make(map[int]bool)
	unchangedCnt := 0

	for _, rel := range targetFiles {
		fullPath := filepath.Join(textRoot, filepath.FromSlash(rel))
		if _, err := os.Stat(fullPath); err != nil {
			continue
		}
		branchDir := filepath.Dir(rel)
		branch := ""
		if branchDir != "." && branchDir != "" {
			branch = strings.ReplaceAll(branchDir, "/", " > ")
		}
		for _, rec := range parseTopicsFromFile(fullPath, branch) {
			if rec.ID <= 0 {
				continue
			}
			prefix := forumIDBucketPrefix(rec.ID)
			if prev, exists := cardsByID[rec.ID]; exists {
				updated := updateForumCardRecord(prev, rec)
				if updated != prev {
					cardsByID[rec.ID] = updated
					dirtyPrefixes[prefix] = true
					if !seenNewIDs[rec.ID] {
						seenUpdIDs[rec.ID] = true
					}
				} else {
					unchangedCnt++
				}
			} else {
				cardsByID[rec.ID] = rec
				dirtyPrefixes[prefix] = true
				seenNewIDs[rec.ID] = true
			}
		}
		if h, ok := meta.TouchedFiles[rel]; ok && h != "" {
			meta.SyncedHashes[rel] = h
		}
		delete(meta.TouchedFiles, rel)
	}

	rewritten := false
	if len(dirtyPrefixes) > 0 {
		if os.MkdirAll(baseDir, 0o750) == nil {
			byPrefix := make(map[string][]ForumGameRecord)
			for _, rec := range cardsByID {
				prefix := forumIDBucketPrefix(rec.ID)
				if dirtyPrefixes[prefix] {
					byPrefix[prefix] = append(byPrefix[prefix], rec)
				}
			}
			allOK := true
			for prefix := range dirtyPrefixes {
				if writeBucketBaseAndIndex(baseDir, prefix, byPrefix[prefix]) != nil {
					allOK = false
				}
			}
			rewritten = allOK
		}
	}

	meta.BatchAdded += len(seenNewIDs)
	meta.BatchUpdated += len(seenUpdIDs)
	meta.BatchUnchanged += unchangedCnt
	if rewritten {
		meta.BatchRewritten = true
	}

	if !forceAll && len(meta.TouchedFiles) > 0 {
		meta.PendingSync = true
		meta.LastSummaryMsg = "Сверка: +" + strconv.Itoa(meta.BatchAdded) + " / ~" + strconv.Itoa(meta.BatchUpdated) + " (осталось " + strconv.Itoa(len(meta.TouchedFiles)) + " стр.)"
		saveForumSessionMetaUnlocked(rootDir, meta)
		return meta
	}

	meta.LastAdded = meta.BatchAdded
	meta.LastUpdated = meta.BatchUpdated
	meta.LastUnchanged = meta.BatchUnchanged
	meta.LastRewritten = meta.BatchRewritten
	meta.BatchAdded = 0
	meta.BatchUpdated = 0
	meta.BatchUnchanged = 0
	meta.BatchRewritten = false
	meta.PendingSync = false
	meta.TouchedFiles = make(map[string]string)
	meta.LastSyncAt = time.Now().Format("02.01.2006 15:04:05")
	if meta.LastAdded == 0 && meta.LastUpdated == 0 {
		meta.LastSummaryMsg = "Без изменений (дубли/актуально)"
	} else {
		meta.LastSummaryMsg = "Добавлено: +" + strconv.Itoa(meta.LastAdded) + " | Обновлено: " + strconv.Itoa(meta.LastUpdated)
	}
	saveForumSessionMetaUnlocked(rootDir, meta)
	return meta
}
