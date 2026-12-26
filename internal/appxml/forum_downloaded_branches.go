package appxml

import (
	"net/http"
	"sort"
	"strings"
)

// GetDownloadedForumBranches returns all branch keys that have SavedPages > 0 in textdata.
func GetDownloadedForumBranches(rootDir string) []string {
	p, ok := loadCatsTreePayload(rootDir)
	if !ok || len(p.Branches) == 0 {
		return nil
	}
	progMap := loadBranchProgressMap(rootDir)
	if len(progMap) == 0 {
		return nil
	}
	hasChild := make(map[string]bool, len(p.Branches))
	for _, br := range p.Branches {
		for depth := 1; depth < len(br.Parts); depth++ {
			hasChild[strings.Join(br.Parts[:depth], " > ")] = true
		}
	}
	seen := make(map[string]struct{}, len(progMap))
	out := make([]string, 0, len(progMap))
	for _, br := range p.Branches {
		if len(br.Parts) == 0 {
			continue
		}
		safe := make([]string, len(br.Parts))
		for i, s := range br.Parts {
			safe[i] = sanitizeSliceName(s)
		}
		if progMap[strings.Join(safe, "/")].SavedPages <= 0 {
			continue
		}
		branchKey := strings.Join(br.Parts, " > ")
		if hasChild[branchKey] {
			branchKey += " > __root__"
		}
		if _, dup := seen[branchKey]; dup {
			continue
		}
		seen[branchKey] = struct{}{}
		out = append(out, branchKey)
	}
	sort.Strings(out)
	return out
}

func (s *Server) handleForumDownloadedBranches(w http.ResponseWriter, _ *http.Request) {
	branches := GetDownloadedForumBranches(resolveProjectRoot())
	if branches == nil {
		branches = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":    len(branches),
		"branches": branches,
	})
}
