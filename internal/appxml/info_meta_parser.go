package appxml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
)

// TorrentOldVer represents a previous version entry from <old>.
type TorrentOldVer struct {
	Hash  string `json:"hash"`
	Time  string `json:"time"`
	Title string `json:"title"`
}

type xmlDirNode struct {
	Name  string        `xml:"name,attr"`
	Files []xmlFileNode `xml:"file"`
	Dirs  []xmlDirNode  `xml:"dir"`
}

type xmlFileNode struct {
	Name string `xml:"name,attr"`
	Size int64  `xml:"size,attr"`
}

type xmlOldNode struct {
	Hash  string `xml:"hash,attr"`
	Time  string `xml:"time,attr"`
	Title string `xml:",chardata"`
}

type xmlTorrentService struct {
	Content string `xml:"content"`
	Forum   struct {
		ID string `xml:"id,attr"`
	} `xml:"forum"`
	Torrent struct {
		Hash      string `xml:"hash,attr"`
		TrackerID string `xml:"tracker_id,attr"`
	} `xml:"torrent"`
	Files []xmlFileNode `xml:"file"`
	Dirs  []xmlDirNode  `xml:"dir"`
	Olds  []xmlOldNode  `xml:"old"`
}

func buildRuTrackerAnnounce(trackerID string) string {
	tid := strings.TrimSpace(trackerID)
	if tid == "" || tid == "1" {
		return "http://bt.t-ru.org/ann?magnet"
	}
	return "http://bt" + tid + ".t-ru.org/ann?magnet"
}

func buildFullMagnetURL(hash, title, trackerURL string) string {
	h := strings.TrimSpace(hash)
	if h == "" {
		return ""
	}
	u := "magnet:?xt=urn:btih:" + url.QueryEscape(h)
	if tr := strings.TrimSpace(title); tr != "" {
		u += "&dn=" + url.QueryEscape(tr)
	}
	if ann := strings.TrimSpace(trackerURL); ann != "" {
		u += "&tr=" + url.QueryEscape(ann)
	}
	return u
}

func collectDirFilesRecursive(prefix string, dirs []xmlDirNode, files []xmlFileNode, out *[]string, total *int) {
	for _, f := range files {
		*total++
		if len(*out) < 250 {
			name := strings.TrimSpace(f.Name)
			if prefix != "" {
				name = prefix + "/" + name
			}
			*out = append(*out, fmt.Sprintf("%s (%s)", name, formatBytesShort(f.Size)))
		}
	}
	for _, d := range dirs {
		nextPrefix := strings.TrimSpace(d.Name)
		if prefix != "" && nextPrefix != "" {
			nextPrefix = prefix + "/" + nextPrefix
		} else if prefix != "" {
			nextPrefix = prefix
		}
		collectDirFilesRecursive(nextPrefix, d.Dirs, d.Files, out, total)
	}
}

func fillTorrentCardMeta(card *TorrentInfoCard, rawBlock []byte) {
	var svc xmlTorrentService
	if xml.NewDecoder(bytes.NewReader(sanitizeXMLBytes(rawBlock))).Decode(&svc) != nil {
		card.TrackerURL = buildRuTrackerAnnounce("")
		card.MagnetURL = buildFullMagnetURL(card.Hash, card.Title, card.TrackerURL)
		return
	}
	if c := strings.TrimSpace(svc.Content); c != "" {
		card.Content = c
	}
	card.ForumID = strings.TrimSpace(svc.Forum.ID)
	card.TrackerURL = buildRuTrackerAnnounce(svc.Torrent.TrackerID)
	card.MagnetURL = buildFullMagnetURL(card.Hash, card.Title, card.TrackerURL)
	collectDirFilesRecursive("", svc.Dirs, svc.Files, &card.Files, &card.FilesTotal)
	if card.FilesTotal > len(card.Files) {
		card.Files = append(card.Files, fmt.Sprintf("... ещё файлов: %d", card.FilesTotal-len(card.Files)))
	}
	for _, o := range svc.Olds {
		if h := strings.ToUpper(strings.TrimSpace(o.Hash)); h != "" {
			card.OldVersions = append(card.OldVersions, TorrentOldVer{
				Hash: h, Time: strings.TrimSpace(o.Time), Title: strings.TrimSpace(o.Title),
			})
		}
	}
}
