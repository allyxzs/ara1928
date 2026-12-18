package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the demo notebook ranking; deterministic byte for byte.
func GraficoSVG() string {
	d := DemoResult()
	const w, rowH = 880, 48
	h := 84 + len(d.Items)*rowH
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">`, w, h, w, h)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#080a10"/>`, w, h)
	b.WriteString(`<text x="24" y="40" fill="#f2f5f9" font-size="22" font-weight="bold" font-family="sans-serif">ARA 1928 — Tasting notebook ranking (overall / 100)</text>`)
	for i, it := range d.Items {
		y := 68 + i*rowH
		bw := int(it.Score * 4.4)
		color := "#22d3ee"
		if i == 0 {
			color = "#f59e0b"
		}
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#dbe7f3" font-size="15" font-family="sans-serif">%s</text>`, y+20, it.Label)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="440" height="24" rx="8" fill="#ffffff18"/>`, y)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="24" rx="8" fill="%s"/>`, y, bw, color)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#a9bccd" font-size="15" font-family="sans-serif">%s · %s</text>`, 312+bw, y+20, it.Value, it.Trait)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
