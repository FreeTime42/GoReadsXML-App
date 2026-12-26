package appxml

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var catsMemCache = struct {
	mu       sync.RWMutex
	payload  catsTreePayload
	hasTree  bool
	arcFiles map[string]bool
	loadedAt time.Time
}{}

func invalidateCatsTreeCache() {
	catsMemCache.mu.Lock()
	catsMemCache.loadedAt = time.Time{}
	catsMemCache.mu.Unlock()
}

func catsTreePath(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "xml", "cats_tree.json")
}

func splitForumPathParts(fRaw string) []string {
	cleanRaw := stripCDATA(fRaw)
	rawParts := strings.Split(cleanRaw, " - ")
	parts := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		if tr := stripCDATA(p); tr != "" {
			parts = append(parts, tr)
		}
	}
	return parts
}

func writeCatsTreeFromCounts(xmlDir, sourceArc string, total int, branchCounts map[string]int, branchIDs map[string]string) {
	branches := make([]forumBranchAgg, 0, len(branchCounts))
	for fRaw, cnt := range branchCounts {
		parts := splitForumPathParts(fRaw)
		if len(parts) > 0 {
			fid := ""
			if branchIDs != nil {
				fid = branchIDs[fRaw]
			}
			branches = append(branches, forumBranchAgg{Parts: parts, Count: cnt, ForumID: fid})
		}
	}
	payload := catsTreePayload{
		UpdatedAt:     time.Now().Format("02.01.2006 15:04"),
		SourceArchive: sourceArc,
		Total:         total,
		Branches:      branches,
	}
	if rawTree, err := json.Marshal(payload); err == nil {
		_ = os.WriteFile(filepath.Join(xmlDir, "cats_tree.json"), rawTree, 0o600)
	}
	invalidateCatsTreeCache()
}

func loadCatsAndArchivesCached(rootDir string) (catsTreePayload, bool, map[string]bool) {
	catsMemCache.mu.RLock()
	if !catsMemCache.loadedAt.IsZero() && time.Since(catsMemCache.loadedAt) < 15*time.Second {
		p, ok, af := catsMemCache.payload, catsMemCache.hasTree, catsMemCache.arcFiles
		catsMemCache.mu.RUnlock()
		return p, ok, af
	}
	catsMemCache.mu.RUnlock()

	var p catsTreePayload
	hasT := false
	if raw, err := os.ReadFile(catsTreePath(rootDir)); err == nil {
		if json.Unmarshal(raw, &p) == nil && len(p.Branches) > 0 {
			hasT = true
		}
	}
	arcDir := filepath.Join(rootDir, "local_data", "xml", "archives")
	af := make(map[string]bool, 1500)
	_ = filepath.WalkDir(arcDir, func(full string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".xml.xz") {
			if verifyXZFileIntegrity(full) {
				if rel, rErr := filepath.Rel(arcDir, full); rErr == nil {
					af[filepath.ToSlash(strings.TrimSuffix(rel, ".xml.xz"))] = true
				}
			}
		}
		return nil
	})
	catsMemCache.mu.Lock()
	catsMemCache.payload, catsMemCache.hasTree, catsMemCache.arcFiles, catsMemCache.loadedAt = p, hasT, af, time.Now()
	catsMemCache.mu.Unlock()
	return p, hasT, af
}

func loadCatsTreePayload(rootDir string) (catsTreePayload, bool) {
	p, ok, _ := loadCatsAndArchivesCached(rootDir)
	return p, ok
}

// GetCategorySummary aggregates child categories at the given path depth from cached cats_tree.json.
func GetCategorySummary(rootDir string, path []string) []CategoryStat {
	p, ok, arcFiles := loadCatsAndArchivesCached(rootDir)
	if !ok {
		return nil
	}
	progMap := loadBranchProgressMap(rootDir)
	depth := len(path)
	counts, infoTot, infoOk := make(map[string]int, 32), make(map[string]int, 32), make(map[string]int, 32)
	fSaved, fTotal := make(map[string]int, 32), make(map[string]int, 32)
	fChecked := make(map[string]time.Time, 32)
	subs := make(map[string]map[string]struct{}, 32)
	selfCount, selfDone := 0, 0
	var selfProg branchGrabProgress

	for _, br := range p.Branches {
		if len(br.Parts) < depth {
			continue
		}
		match := true
		for i := range depth {
			if !strings.EqualFold(br.Parts[i], path[i]) {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		safe := make([]string, len(br.Parts))
		for i, s := range br.Parts {
			safe[i] = sanitizeSliceName(s)
		}
		relKey := strings.Join(safe, "/")
		hasArc := arcFiles[relKey] || (len(safe) > 0 && arcFiles[safe[0]])
		bp := progMap[relKey]
		if len(br.Parts) == depth {
			selfCount += br.Count
			if hasArc {
				selfDone = 1
			}
			selfProg = bp
			continue
		}
		key := br.Parts[depth]
		counts[key] += br.Count
		infoTot[key]++
		if hasArc {
			infoOk[key]++
		}
		fSaved[key] += bp.SavedPages
		fTotal[key] += bp.TotalPages
		if bp.CheckedAt.After(fChecked[key]) {
			fChecked[key] = bp.CheckedAt
		}
		if len(br.Parts) > depth+1 {
			if subs[key] == nil {
				subs[key] = make(map[string]struct{})
			}
			subs[key][br.Parts[depth+1]] = struct{}{}
		}
	}

	out := make([]CategoryStat, 0, len(counts)+1)
	for name, cnt := range counts {
		nodePath := append(append([]string(nil), path...), name)
		hasI, stI := len(brDoneCheck(infoOk[name], infoTot[name])) > 0, brDoneCheck(infoOk[name], infoTot[name])
		if stI == "" {
			stI = "none"
		}
		chkStr := ""
		if !fChecked[name].IsZero() {
			chkStr = fChecked[name].Format("02.01.2006 15:04")
		}
		out = append(out, CategoryStat{
			Name: name, Path: nodePath, Count: cnt, SubCount: len(subs[name]),
			HasInfo: hasI, InfoDone: infoOk[name], InfoTotal: infoTot[name], InfoState: stI,
			ForumSavedPages: fSaved[name], ForumTotalPages: fTotal[name], ForumCheckedAt: chkStr,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	if depth > 0 && selfCount > 0 {
		hasI, stI := selfDone > 0, brDoneCheck(selfDone, 1)
		if stI == "" {
			stI = "none"
		}
		chkStr := ""
		if !selfProg.CheckedAt.IsZero() {
			chkStr = selfProg.CheckedAt.Format("02.01.2006 15:04")
		}
		rootItem := CategoryStat{
			Name: "📄 Темы корня «" + path[depth-1] + "»", Path: append(append([]string(nil), path...), "__root__"),
			Count: selfCount, SubCount: 0, HasInfo: hasI, InfoDone: selfDone, InfoTotal: 1, InfoState: stI,
			ForumSavedPages: selfProg.SavedPages, ForumTotalPages: selfProg.TotalPages, ForumCheckedAt: chkStr,
		}
		out = append([]CategoryStat{rootItem}, out...)
	}
	return out
}

func brDoneCheck(done, total int) string {
	if total > 0 && done >= total {
		return "full"
	}
	if done > 0 {
		return "partial"
	}
	return ""
}
