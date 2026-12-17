package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders level bars per reach, deterministic byte-for-byte.
func ChartSVG(readings []Reading) string {
	rs := append([]Reading(nil), readings...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].LevelM > rs[j].LevelM })
	colors := map[string]string{"normal": "#22c55e", "attention": "#facc15", "alert": "#fb923c", "flood": "#ef4444"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="River levels by reach">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#07141f"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e8f6ff">ARA 1000 — River level by reach (m)</text>` + "\n")
	// threshold lines: scale 0..6m -> x 240..800
	for _, th := range []struct {
		v float64
		l string
	}{{3, "attention 3m"}, {4, "alert 4m"}, {5, "flood 5m"}} {
		x := 240 + th.v/6*560
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="410" stroke="#38bdf8" stroke-dasharray="5 5" opacity="0.6"/><text x="%.1f" y="432" font-family="monospace" font-size="13" fill="#7dd3fc">%s</text>`+"\n", x, x, x-30, th.l))
	}
	for i, r := range rs {
		y := 86 + i*64
		status, _ := LevelStatus(r.LevelM)
		w := r.LevelM / 6 * 560
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#cfe9f7">%s</text>`, y+22, r.Reach))
		b.WriteString(fmt.Sprintf(`<rect x="240" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, y, w, colors[status]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.2f m</text>`+"\n", 252+w, y+22, r.LevelM))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
