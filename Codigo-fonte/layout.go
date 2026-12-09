package main

// Limit UI scale only when the minimum window would exceed the work area.
// The UI remains scalable; the OS taskbar area is reserved.
func fitScale(requested float64, workWidth, workHeight int) float64 {
	if requested < 0.8 {
		requested = 0.8
	}
	if workWidth <= 0 || workHeight <= 0 {
		return requested
	}
	limit := float64(workWidth-24) / 1120
	if h := float64(workHeight-24) / 820; h < limit {
		limit = h
	}
	if limit < 0.8 {
		limit = 0.8
	}
	if limit < requested {
		return limit
	}
	return requested
}
