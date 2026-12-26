package appxml

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ForumSaveResult describes the outcome of saving one pasted forum page.
type ForumSaveResult struct {
	BranchRel     string `json:"branch_rel"`
	PageNum       int    `json:"page_num"`
	TotalPages    int    `json:"total_pages"`
	SavedCount    int    `json:"saved_count"`
	MissingCount  int    `json:"missing_count"`
	MissingRanges string `json:"missing_ranges"`
	Overwritten   bool   `json:"overwritten"`
}

// ForumGrabStatus reports the count of captured forum pages and branches for Slot 5.
type ForumGrabStatus struct {
	Ready         bool `json:"ready"`
	PagesCount    int  `json:"pages_count"`
	BranchesCount int  `json:"branches_count"`
}

// GetForumGrabStatus scans local_data/textdata/ and returns captured pages/branches count.
func GetForumGrabStatus(rootDir string) ForumGrabStatus {
	textRoot := filepath.Join(rootDir, "local_data", "textdata")
	var st ForumGrabStatus
	branches := make(map[string]struct{})
	_ = filepath.WalkDir(textRoot, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
			st.PagesCount++
			branches[filepath.Dir(p)] = struct{}{}
		}
		return nil
	})
	st.BranchesCount = len(branches)
	st.Ready = st.PagesCount > 0
	return st
}

// SaveForumPageText validates pasted forum page text, detects branch/page, and saves 00XX.txt.
func SaveForumPageText(rootDir, rawText string) (ForumSaveResult, error) {
	norm := strings.ReplaceAll(rawText, "\r\n", "\n")
	if strings.TrimSpace(norm) == "" {
		return ForumSaveResult{}, errors.New("буфер пуст")
	}
	if err := validateForumPage(norm); err != nil {
		return ForumSaveResult{}, err
	}
	crumbs := extractBreadcrumbs(strings.Split(norm, "\n"))
	if len(crumbs) == 0 {
		return ForumSaveResult{}, errors.New("не определена цепочка разделов (»)")
	}
	pageNum, totalPages := detectPageNumbers(norm)
	if pageNum <= 0 || totalPages <= 0 {
		return ForumSaveResult{}, errors.New("не определён номер страницы (Страница X из Y)")
	}

	safeParts := make([]string, 0, len(crumbs))
	for _, c := range crumbs {
		safeParts = append(safeParts, sanitizeSliceName(c))
	}
	textRoot := filepath.Join(rootDir, "local_data", "textdata")
	branchDir := filepath.Join(append([]string{textRoot}, safeParts...)...)
	if mkErr := os.MkdirAll(branchDir, 0o750); mkErr != nil {
		return ForumSaveResult{}, fmt.Errorf("mkdir branch: %w", mkErr)
	}

	fullPath := filepath.Join(branchDir, fmt.Sprintf("%04d.txt", pageNum))
	_, statErr := os.Stat(fullPath)
	if wErr := os.WriteFile(fullPath, []byte(norm), 0o600); wErr != nil {
		return ForumSaveResult{}, fmt.Errorf("write page: %w", wErr)
	}
	invalidateBranchProgressCache()
	savedCnt, missCnt, missRanges := FormatMissingPageRanges(branchDir, totalPages)
	return ForumSaveResult{
		BranchRel:     strings.Join(crumbs, " > "),
		PageNum:       pageNum,
		TotalPages:    totalPages,
		SavedCount:    savedCnt,
		MissingCount:  missCnt,
		MissingRanges: missRanges,
		Overwritten:   statErr == nil,
	}, nil
}
