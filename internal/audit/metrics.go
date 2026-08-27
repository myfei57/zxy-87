package audit

func (r *Recorder) Counts() map[string]int {
	counts := map[string]int{}
	for _, rec := range r.st.AuditLog() {
		counts[rec.Kind]++
	}
	return counts
}

func (r *Recorder) Total() int {
	return len(r.st.AuditLog())
}
