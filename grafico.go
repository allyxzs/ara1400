package main

import (
	"fmt"
	"math"
	"strings"
)

// ChartSVG renders orbital period (log scale) per satellite, deterministic
// byte-for-byte, colored by regime.
func ChartSVG(sats []Satellite) string {
	s, err := Analyze(sats)
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 120\"></svg>\n"
	}
	colors := map[string]string{"LEO": "#7dd3fc", "MEO": "#a78bfa", "GEO": "#fbbf24", "HEO": "#fb7185"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 540" role="img" aria-label="Orbital period by satellite">` + "\n")
	b.WriteString(`<rect width="880" height="540" fill="#04101f"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#eaf7ff">ARA 1400 — Orbital period by satellite (log scale)</text>` + "\n")
	// log scale: period 60 min .. 2000 min -> x 240..760
	scale := func(min float64) float64 {
		return 240 + (math.Log10(min)-math.Log10(60))/(math.Log10(2000)-math.Log10(60))*520
	}
	for _, tick := range []struct {
		v float64
		l string
	}{{90, "90min"}, {360, "6h"}, {720, "12h"}, {1440, "24h"}} {
		x := scale(tick.v)
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="470" stroke="#7dd3fc" stroke-dasharray="5 5" opacity="0.45"/><text x="%.1f" y="494" font-family="monospace" font-size="13" fill="#7dd3fc">%s</text>`+"\n", x, x, x-16, tick.l))
	}
	for i, r := range s.Reports {
		y := 86 + i*54
		w := scale(r.PeriodMin) - 240
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#d7f0ff">%s</text>`, y+22, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="240" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[r.Regime]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%s · %s</text>`+"\n", 252+w, y+21, r.PeriodHuman, r.Regime))
	}
	b.WriteString(`<text x="40" y="524" font-family="monospace" font-size="13" fill="#8fc7e8">Simplified Kepler estimates — not official ephemerides/TLE.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
