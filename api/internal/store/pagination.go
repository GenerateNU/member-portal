package store

// splitPage takes rows fetched with LIMIT limit+1 and returns the page, and whether more rows follow it.
func splitPage[T any](rows []T, limit int) (page []T, more bool) {
	if len(rows) > limit {
		return rows[:limit], true
	}
	return rows, false
}
