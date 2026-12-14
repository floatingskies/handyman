package ui

// clampIndex keeps i inside a list of n items.
func clampIndex(i, n int) int {
	if n <= 0 {
		return 0
	}
	return min(max(i, 0), n-1)
}

// splitPanels sizes a list panel and a detail panel. The panels stack
// vertically when the window is narrower than stackAt.
func splitPanels(w, h, listPercent, minList, minDetail, stackAt int) (listW, listH, detailW, detailH int, stacked bool) {
	if w < stackAt {
		listH = max(6, h*6/10)
		detailH = h - listH - 1
		if detailH < 5 {
			detailH = 5
			listH = h - detailH - 1
		}
		return w, max(4, listH), w, max(1, detailH), true
	}
	listW = max(w*listPercent/100, minList)
	detailW = w - listW - 1
	if detailW < minDetail {
		detailW = minDetail
		listW = w - detailW - 1
	}
	return listW, h, detailW, h, false
}
