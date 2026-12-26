package appxml

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var procGetKeyState = modUser32.NewProc("GetKeyState")

func isCapsLockOn() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	v, _, _ := procGetKeyState.Call(0x14)
	return (v & 1) != 0
}

func loadForumDiffScope(rootDir string) (map[int]bool, []string, string) {
	items := LoadForumAutoQueue(rootDir)
	if len(items) == 0 {
		return nil, nil, ""
	}
	ids := make(map[int]bool, len(items))
	var scopes, names []string
	for _, it := range items {
		fid, err := strconv.Atoi(strings.TrimSpace(it.ForumID))
		if err != nil || fid <= 0 {
			continue
		}
		if it.Branch != "" {
			scopes = append(scopes, it.Branch)
		}
		if !ids[fid] {
			ids[fid] = true
			if len(names) < 2 {
				leaf := it.Branch
				if p := strings.Split(it.Branch, " > "); len(p) > 0 {
					leaf = p[len(p)-1]
				}
				names = append(names, fmt.Sprintf("%s (#%d)", leaf, fid))
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil, ""
	}
	label := strings.Join(names, ", ")
	if len(ids) > 2 {
		label += fmt.Sprintf(" +%d", len(ids)-2)
	}
	return ids, scopes, label
}

func rowMatchesForumDiffScope(r SearchHitRow, scope map[int]bool, xmlIDMap map[string]int) bool {
	if len(scope) == 0 {
		return true
	}
	if r.ForumID > 0 && scope[r.ForumID] {
		return true
	}
	if xid := resolveXMLForumID(r.Forum, xmlIDMap); xid > 0 && scope[xid] {
		return true
	}
	return false
}

func collectScopedXMLGreenIDs(rootDir string, scopes []string, idx map[string]ForumDiffIndexEntry, rawDir string, skip map[string]bool) []string {
	if len(scopes) == 0 {
		return nil
	}
	rows, _, _, _ := SearchInXMLBase(rootDir, "", scopes, 1<<30, "id_desc")
	var out []string
	for _, r := range rows {
		if r.ID <= 0 {
			continue
		}
		idStr := strconv.Itoa(r.ID)
		if skip[idStr] || idx[idStr].Status != "" {
			continue
		}
		skip[idStr] = true
		if _, err := os.Stat(filepath.Join(rawDir, idStr+".json")); err == nil {
			continue
		}
		out = append(out, idStr)
	}
	return out
}
