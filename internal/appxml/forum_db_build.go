package appxml

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const forumCardsBucketSpan = 1000000

func forumCardsDir(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "forum_cards")
}

func forumIDBucketPrefix(id int) string {
	if id < 0 {
		id = 0
	}
	b := id / forumCardsBucketSpan
	return fmt.Sprintf("%dk", b*1000)
}

func forumBucketBaseFile(id int) string {
	return forumIDBucketPrefix(id) + "_b.jsonl"
}

func forumBucketIndexFile(id int) string {
	return forumIDBucketPrefix(id) + "_i.tsv"
}

func isLowPriorityBranch(branch string) bool {
	low := strings.ToLower(branch)
	return strings.Contains(low, "новинк") || strings.Contains(low, "некондиц")
}

// updateForumCardRecord merges fresh HTML card data into an existing card anchored by unique ID.
func updateForumCardRecord(prev, fresh ForumGameRecord) ForumGameRecord {
	if fresh.URL != "" {
		prev.URL = fresh.URL
	}
	if fresh.DLURL != "" {
		prev.DLURL = fresh.DLURL
	}
	if fresh.Branch != "" && fresh.Branch != prev.Branch {
		if prev.Branch == "" || !isLowPriorityBranch(fresh.Branch) || isLowPriorityBranch(prev.Branch) {
			prev.Branch = fresh.Branch
		}
	}
	if fresh.ForumID > 0 {
		prev.ForumID = fresh.ForumID
	}
	if fresh.CatID > 0 {
		prev.CatID = fresh.CatID
	}
	if fresh.Status != "" {
		prev.Status = fresh.Status
	}
	if fresh.Title != "" {
		prev.Title = fresh.Title
	}
	if fresh.Author != "" {
		prev.Author = fresh.Author
		if fresh.AuthorID > 0 {
			prev.AuthorID = fresh.AuthorID
		}
	}
	if fresh.Size != "" {
		prev.Size = fresh.Size
		prev.SizeBytes = fresh.SizeBytes
	}
	prev.Seeders = fresh.Seeders
	prev.Leechers = fresh.Leechers
	if fresh.Replies >= prev.Replies {
		prev.Replies = fresh.Replies
	}
	if fresh.Downloads >= prev.Downloads {
		prev.Downloads = fresh.Downloads
	}
	if fresh.LastPostAt != "" && fresh.LastPostAt >= prev.LastPostAt {
		prev.LastPostAt = fresh.LastPostAt
		if fresh.LastPostAuthor != "" {
			prev.LastPostAuthor = fresh.LastPostAuthor
		}
		if fresh.LastPostID > 0 {
			prev.LastPostID = fresh.LastPostID
		}
	}
	return prev
}

func loadExistingForumCards(baseDir string) map[int]ForumGameRecord {
	existing := make(map[int]ForumGameRecord, 65536)
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return existing
	}
	for _, d := range entries {
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), "_b.jsonl") {
			continue
		}
		f, oErr := os.Open(filepath.Join(baseDir, d.Name())) // #nosec G304
		if oErr != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := bytes.TrimSpace(sc.Bytes())
			if len(line) == 0 {
				continue
			}
			var rec ForumGameRecord
			if json.Unmarshal(line, &rec) == nil && rec.ID > 0 {
				existing[rec.ID] = rec
			}
		}
		_ = f.Close()
	}
	return existing
}

func countLinesInFile(path string) int {
	f, err := os.Open(path) // #nosec G304
	if err != nil {
		return 0
	}
	defer func() { _ = f.Close() }()
	count := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) > 0 {
			count++
		}
	}
	return count
}

// GetForumDBStatus inspects local_data/forum_cards (*_b.jsonl + *_i.tsv) and returns total cards, files, size, and timestamp.
func GetForumDBStatus(rootDir string) ForumDBStatus {
	baseDir := forumCardsDir(rootDir)
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return ForumDBStatus{Ready: false}
	}

	baseFiles := 0
	cardsCount := 0
	var totalBytes int64
	var latestMod time.Time

	for _, d := range entries {
		if d.IsDir() {
			continue
		}
		low := strings.ToLower(d.Name())
		if !strings.HasSuffix(low, "_b.jsonl") && !strings.HasSuffix(low, "_i.tsv") {
			continue
		}
		if info, iErr := d.Info(); iErr == nil {
			totalBytes += info.Size()
			if info.ModTime().After(latestMod) {
				latestMod = info.ModTime()
			}
		}
		if strings.HasSuffix(low, "_b.jsonl") {
			baseFiles++
			cardsCount += countLinesInFile(filepath.Join(baseDir, d.Name()))
		}
	}

	if cardsCount == 0 {
		return ForumDBStatus{Ready: false}
	}
	if latestMod.IsZero() {
		latestMod = time.Now()
	}
	return ForumDBStatus{
		Ready:     true,
		Count:     cardsCount,
		Files:     baseFiles,
		Buckets:   baseFiles,
		SizeMB:    float64(int(float64(totalBytes)*100/1048576.0)) / 100.0,
		UpdatedAt: latestMod.Format("02.01.2006 15:04"),
	}
}

func writeBucketBaseAndIndex(baseDir, prefix string, list []ForumGameRecord) error {
	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})

	var baseBuf bytes.Buffer
	var idxBuf bytes.Buffer
	baseBuf.Grow(len(list) * 320)
	idxBuf.Grow(len(list) * 24)

	var offset int64
	for i, rec := range list {
		raw, err := json.Marshal(rec)
		if err != nil {
			return err
		}
		lineNum := i + 1
		_, _ = fmt.Fprintf(&idxBuf, "%d\t%d\t%d\n", rec.ID, lineNum, offset)
		baseBuf.Write(raw)
		baseBuf.WriteByte('\n')
		offset += int64(len(raw)) + 1
	}

	basePath := filepath.Join(baseDir, prefix+"_b.jsonl")
	baseTmp := basePath + ".tmp"
	if err := os.WriteFile(baseTmp, baseBuf.Bytes(), 0o600); err != nil {
		return err
	}
	if err := os.Rename(baseTmp, basePath); err != nil {
		_ = os.Remove(baseTmp)
		return err
	}

	idxPath := filepath.Join(baseDir, prefix+"_i.tsv")
	idxTmp := idxPath + ".tmp"
	if err := os.WriteFile(idxTmp, idxBuf.Bytes(), 0o600); err != nil {
		return err
	}
	if err := os.Rename(idxTmp, idxPath); err != nil {
		_ = os.Remove(idxTmp)
		return err
	}
	return nil
}

// BuildGamesForumDB incrementally merges new/updated cards from local_data/textdata into
// 1M-ID buckets (<N>k_b.jsonl + <N>k_i.tsv) inside local_data/forum_cards.
func BuildGamesForumDB(rootDir string) (ForumDBStatus, error) {
	textRoot := filepath.Join(rootDir, "local_data", "textdata")
	if _, err := os.Stat(textRoot); err != nil {
		return ForumDBStatus{}, fmt.Errorf("папка local_data/textdata не найдена")
	}

	var txtFiles []string
	_ = filepath.WalkDir(textRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
			return nil
		}
		txtFiles = append(txtFiles, p)
		return nil
	})

	baseDir := forumCardsDir(rootDir)
	cardsByID := loadExistingForumCards(baseDir)
	dirtyPrefixes := make(map[string]bool)
	parsedAny := false

	for _, p := range txtFiles {
		relDir, rErr := filepath.Rel(textRoot, filepath.Dir(p))
		branch := ""
		if rErr == nil && relDir != "." {
			branch = strings.ReplaceAll(relDir, string(filepath.Separator), " > ")
		}
		for _, rec := range parseTopicsFromFile(p, branch) {
			if rec.ID <= 0 {
				continue
			}
			parsedAny = true
			prefix := forumIDBucketPrefix(rec.ID)
			if prev, exists := cardsByID[rec.ID]; exists {
				updated := updateForumCardRecord(prev, rec)
				if updated != prev {
					cardsByID[rec.ID] = updated
					dirtyPrefixes[prefix] = true
				}
			} else {
				cardsByID[rec.ID] = rec
				dirtyPrefixes[prefix] = true
			}
		}
	}

	if !parsedAny && len(cardsByID) == 0 {
		return ForumDBStatus{}, fmt.Errorf("в сохранённых HTML-страницах не найдено ни одной карточки")
	}

	if len(dirtyPrefixes) > 0 {
		if err := os.MkdirAll(baseDir, 0o750); err != nil {
			return ForumDBStatus{}, err
		}
		byPrefix := make(map[string][]ForumGameRecord)
		for _, rec := range cardsByID {
			prefix := forumIDBucketPrefix(rec.ID)
			if dirtyPrefixes[prefix] {
				byPrefix[prefix] = append(byPrefix[prefix], rec)
			}
		}
		for prefix := range dirtyPrefixes {
			if err := writeBucketBaseAndIndex(baseDir, prefix, byPrefix[prefix]); err != nil {
				return ForumDBStatus{}, err
			}
		}
	}

	forumMetaMu.Lock()
	liveCardsCache = cardsByID
	liveCardsRootDir = rootDir
	forumMetaMu.Unlock()

	return GetForumDBStatus(rootDir), nil
}

// LookupForumCardByID finds a card by topic ID using the bucket index (<N>k_i.tsv) and reads its single line via Seek.
func LookupForumCardByID(rootDir string, id int) (ForumGameRecord, bool) {
	if id <= 0 {
		return ForumGameRecord{}, false
	}
	baseDir := forumCardsDir(rootDir)
	idxPath := filepath.Join(baseDir, forumBucketIndexFile(id))
	idxData, err := os.ReadFile(idxPath) // #nosec G304
	if err != nil {
		return ForumGameRecord{}, false
	}

	targetPrefix := strconv.Itoa(id) + "\t"
	var offset int64 = -1
	for _, line := range strings.Split(string(idxData), "\n") {
		if strings.HasPrefix(line, targetPrefix) {
			parts := strings.Split(strings.TrimSpace(line), "\t")
			if len(parts) >= 3 {
				if off, pErr := strconv.ParseInt(parts[2], 10, 64); pErr == nil {
					offset = off
				}
			}
			break
		}
	}
	if offset < 0 {
		return ForumGameRecord{}, false
	}

	basePath := filepath.Join(baseDir, forumBucketBaseFile(id))
	f, err := os.Open(basePath) // #nosec G304
	if err != nil {
		return ForumGameRecord{}, false
	}
	defer func() { _ = f.Close() }()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return ForumGameRecord{}, false
	}
	reader := bufio.NewReader(f)
	rawLine, err := reader.ReadBytes('\n')
	if err != nil && len(rawLine) == 0 {
		return ForumGameRecord{}, false
	}
	var rec ForumGameRecord
	if json.Unmarshal(bytes.TrimSpace(rawLine), &rec) != nil || rec.ID != id {
		return ForumGameRecord{}, false
	}
	return rec, true
}

// ResetGamesForumDB removes local_data/forum_cards directory and resets session reconciliation metadata.
func ResetGamesForumDB(rootDir string) {
	_ = os.RemoveAll(forumCardsDir(rootDir))
	forumMetaMu.Lock()
	liveCardsCache = nil
	liveCardsRootDir = ""
	_ = os.Remove(forumSessionMetaPath(rootDir))
	forumMetaMu.Unlock()
}
