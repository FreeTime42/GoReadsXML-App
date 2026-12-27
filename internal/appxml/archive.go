package appxml

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ArchiveStatus describes the detected primary .xml.xz dump for Slot 1.
type ArchiveStatus struct {
	Ready     bool    `json:"ready"`
	FileName  string  `json:"file_name"`
	RelPath   string  `json:"rel_path"`
	SizeBytes int64   `json:"size_bytes"`
	SizeGB    float64 `json:"size_gb"`
	UpdatedAt string  `json:"updated_at"`
	Tool      string  `json:"tool"`
	Error     string  `json:"error,omitempty"`
}

// AutoHideXML moves any *.xml.xz archive dropped into rootDir or bin/ into local_data/xml/.
func AutoHideXML(rootDir string) {
	xmlDir := filepath.Join(rootDir, "local_data", "xml")
	_ = os.MkdirAll(xmlDir, 0o750)
	dirs := []string{rootDir, filepath.Join(rootDir, "bin")}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		if exeDir != rootDir && exeDir != filepath.Join(rootDir, "bin") {
			dirs = append(dirs, exeDir)
		}
	}
	for _, d := range dirs {
		matches, _ := filepath.Glob(filepath.Join(d, "*.xml.xz"))
		for _, src := range matches {
			dst := filepath.Join(xmlDir, filepath.Base(src))
			if src == dst {
				continue
			}
			_ = os.Remove(dst)
			_ = os.Rename(src, dst)
		}
	}
}

// InspectPrimaryArchive moves new dumps to local_data/xml/ and returns status of the newest *.xml.xz.
func InspectPrimaryArchive(rootDir string) ArchiveStatus {
	AutoHideXML(rootDir)
	tool := ResolveXZTool()
	xmlDir := filepath.Join(rootDir, "local_data", "xml")
	matches, _ := filepath.Glob(filepath.Join(xmlDir, "*.xml.xz"))
	if len(matches) == 0 {
		return ArchiveStatus{
			Ready: false,
			Tool:  tool,
			Error: "Положите *.xml.xz в корень проекта или local_data/xml/",
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		infoI, errI := os.Stat(matches[i])
		infoJ, errJ := os.Stat(matches[j])
		if errI != nil || errJ != nil {
			return matches[i] > matches[j]
		}
		return infoI.ModTime().After(infoJ.ModTime())
	})
	best := matches[0]
	info, err := os.Stat(best)
	if err != nil {
		return ArchiveStatus{Ready: false, Tool: tool, Error: fmt.Sprintf("Ошибка файла: %v", err)}
	}
	sizeGB := float64(info.Size()) / (1024 * 1024 * 1024)
	errMsg := ""
	if tool == "" {
		errMsg = "Архив найден, но не обнаружен 7-Zip (установите 7-Zip или положите 7z.exe / 7za.exe в папку bin/)"
	}
	return ArchiveStatus{
		Ready:     tool != "",
		FileName:  filepath.Base(best),
		RelPath:   filepath.ToSlash(filepath.Join("local_data", "xml", filepath.Base(best))),
		SizeBytes: info.Size(),
		SizeGB:    float64(int(sizeGB*100)) / 100,
		UpdatedAt: info.ModTime().Format("02.01.2006 15:04"),
		Tool:      tool,
		Error:     errMsg,
	}
}
