package appxml

type missedForumPage struct {
	Branch  string
	BaseURL string
	Page    int
	Total   int
}

func (st *forumSessionStats) addMissed(branch, baseURL string, page, total int) {
	for _, m := range st.missed {
		if m.Branch == branch && m.Page == page {
			return
		}
	}
	st.missed = append(st.missed, missedForumPage{
		Branch:  branch,
		BaseURL: baseURL,
		Page:    page,
		Total:   total,
	})
}

func (st *forumSessionStats) removeMissed(branch string, page int) {
	out := st.missed[:0]
	for _, m := range st.missed {
		if m.Branch == branch && m.Page == page {
			continue
		}
		out = append(out, m)
	}
	st.missed = out
}
