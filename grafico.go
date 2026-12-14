package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

var markerColors = map[string]string{
	"FIXME": "#a4261f", "HACK": "#c25e1e", "XXX": "#8a6d1f",
	"TODO": "#2e5a6b", "NOTE": "#5c6b3c",
}

func pct(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f%%", v), ".", ",", 1)
}

// compassRose desenha a rosa dos ventos: 16 pontas, as cardeais longas
// em tinta e vermelho de lacre, com N, L, S, O gravados.
func compassRose(cx, cy, r float64) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#6b5322" stroke-width="1.5"/>`+"\n", cx, cy, r)
	fmt.Fprintf(&sb, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#6b5322" stroke-dasharray="2 4"/>`+"\n", cx, cy, r*0.78)
	for i := 0; i < 16; i++ {
		ang := float64(i) * math.Pi / 8
		length := r * 0.55
		half := 0.10
		fill := "#8a6d3b"
		if i%4 == 0 {
			length = r
			half = 0.16
			fill = "#3d2f16"
		} else if i%2 == 0 {
			length = r * 0.78
			fill = "#a4261f"
		}
		tipX, tipY := cx+length*math.Sin(ang), cy-length*math.Cos(ang)
		lX, lY := cx+r*0.14*math.Sin(ang-half*3), cy-r*0.14*math.Cos(ang-half*3)
		rX, rY := cx+r*0.14*math.Sin(ang+half*3), cy-r*0.14*math.Cos(ang+half*3)
		fmt.Fprintf(&sb, `<polygon points="%.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="%s" fill-opacity="0.88"/>`+"\n",
			tipX, tipY, lX, lY, rX, rY, fill)
	}
	fmt.Fprintf(&sb, `<circle cx="%.0f" cy="%.0f" r="5" fill="#e9dcba" stroke="#3d2f16" stroke-width="1.5"/>`+"\n", cx, cy)
	for _, lbl := range []struct {
		t    string
		dx   float64
		dy   float64
		bold bool
	}{
		{"N", 0, -r - 8, true}, {"L", r + 12, 5, false},
		{"S", 0, r + 20, false}, {"O", -r - 12, 5, false},
	} {
		weight := "normal"
		if lbl.bold {
			weight = "bold"
		}
		fmt.Fprintf(&sb, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Georgia, serif" font-size="16" font-weight="%s" fill="#3d2f16">%s</text>`+"\n",
			cx+lbl.dx, cy+lbl.dy, weight, lbl.t)
	}
	return sb.String()
}

// islandBlob desenha uma ilha de contorno irregular, determinístico a
// partir do nome do módulo: a mesma ilha tem sempre a mesma costa.
func islandBlob(cx, cy, r float64, seed string) string {
	h := 7
	for _, ch := range seed {
		h = (h*31 + int(ch)) % 9973
	}
	pts := []string{}
	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi / 6
		wobble := 0.72 + float64((h>>(i%9))%40)/100.0
		x := cx + r*wobble*1.35*math.Cos(ang)
		y := cy + r*wobble*0.72*math.Sin(ang)
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	return strings.Join(pts, " ")
}

// generateGrafico desenha a carta náutica da demo: papel de navegação
// com grade de coordenadas, rosa dos ventos, módulos como ilhas ligadas
// por rota pontilhada, baixios sinalizados e o derroteiro ao pé.
// Sem carimbo de tempo: o SVG comitado confere byte a byte com o gerado.
func generateGrafico(rep Report) string {
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Carta náutica do ARA 434 Bússola">` + "\n")
	sb.WriteString(`<rect width="820" height="460" fill="#e9dcba"/>` + "\n")
	// Grade de coordenadas da carta.
	for x := 82; x < 820; x += 82 {
		fmt.Fprintf(&sb, `<line x1="%d" y1="14" x2="%d" y2="446" stroke="#c9b47e" stroke-width="0.7"/>`+"\n", x, x)
		fmt.Fprintf(&sb, `<text x="%d" y="26" text-anchor="middle" font-family="Georgia, serif" font-size="10" fill="#8a6d3b">%d°W</text>`+"\n", x, 58-x/82*2)
	}
	for y := 60; y < 460; y += 46 {
		fmt.Fprintf(&sb, `<line x1="14" y1="%d" x2="806" y2="%d" stroke="#c9b47e" stroke-width="0.7"/>`+"\n", y, y)
		fmt.Fprintf(&sb, `<text x="20" y="%d" font-family="Georgia, serif" font-size="10" fill="#8a6d3b">%d°S</text>`+"\n", y-4, 8+y/46*2)
	}
	sb.WriteString(`<rect x="14" y="14" width="792" height="432" fill="none" stroke="#6b5322" stroke-width="2.5"/>` + "\n")
	sb.WriteString(`<rect x="21" y="21" width="778" height="418" fill="none" stroke="#6b5322" stroke-width="0.8"/>` + "\n")

	// Cartucho do título, como nas cartas antigas.
	sb.WriteString(`<rect x="40" y="38" width="348" height="84" fill="#f2e7c9" stroke="#6b5322" stroke-width="1.8"/>` + "\n")
	sb.WriteString(`<rect x="46" y="44" width="336" height="72" fill="none" stroke="#6b5322" stroke-width="0.7"/>` + "\n")
	sb.WriteString(`<text x="214" y="74" text-anchor="middle" font-family="Georgia, serif" font-size="27" letter-spacing="5" fill="#3d2f16">BÚSSOLA · 434</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="214" y="96" text-anchor="middle" font-family="Georgia, serif" font-style="italic" font-size="14" fill="#6b5322">%s</text>`+"\n", html.EscapeString(slogan))
	fmt.Fprintf(&sb, `<text x="214" y="113" text-anchor="middle" font-family="Georgia, serif" font-size="11" fill="#6b5322">%d baixios · %d ilhas · levantada em %s</text>`+"\n",
		rep.Total, len(rep.Modules), rep.RefDate)

	sb.WriteString(compassRose(698, 104, 56))

	// Ilhas (módulos) e a rota pontilhada que as liga.
	slots := [][2]float64{{168, 252}, {408, 208}, {628, 282}, {268, 318}, {540, 150}, {120, 160}}
	centers := make([][2]float64, 0, len(rep.Modules))
	for i := range rep.Modules {
		centers = append(centers, slots[i%len(slots)])
	}
	if len(centers) > 1 {
		pts := []string{}
		for _, c := range centers {
			pts = append(pts, fmt.Sprintf("%.0f,%.0f", c[0], c[1]))
		}
		fmt.Fprintf(&sb, `<polyline points="%s" fill="none" stroke="#a4261f" stroke-width="2" stroke-dasharray="1 7" stroke-linecap="round"/>`+"\n",
			strings.Join(pts, " "))
	}
	for i, ms := range rep.Modules {
		c := centers[i]
		r := 34 + float64(ms.Count)*5
		if r > 64 {
			r = 64
		}
		fmt.Fprintf(&sb, `<polygon points="%s" fill="#dcc48d" stroke="#6b5322" stroke-width="1.8"/>`+"\n",
			islandBlob(c[0], c[1], r, ms.Module))
		fmt.Fprintf(&sb, `<polygon points="%s" fill="none" stroke="#8a6d3b" stroke-dasharray="3 4"/>`+"\n",
			islandBlob(c[0], c[1], r*0.68, ms.Module))
		fmt.Fprintf(&sb, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Georgia, serif" font-size="16" font-style="italic" fill="#3d2f16">%s</text>`+"\n",
			c[0], c[1]-2, html.EscapeString(ms.Module))
		fmt.Fprintf(&sb, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Georgia, serif" font-size="11" fill="#6b5322">%d baixios · %s</text>`+"\n",
			c[0], c[1]+15, ms.Count, pct(ms.SharePct))
		// Sinal de baixio: cruz dentro de círculo pontilhado, ao largo da ilha.
		bx, by := c[0]+r*1.25, c[1]-r*0.55
		fmt.Fprintf(&sb, `<circle cx="%.0f" cy="%.0f" r="11" fill="none" stroke="#a4261f" stroke-dasharray="2 3"/>`+"\n", bx, by)
		fmt.Fprintf(&sb, `<path d="M %.0f %.0f l 10 10 M %.0f %.0f l -10 10" stroke="#a4261f" stroke-width="2"/>`+"\n",
			bx-5, by-5, bx+5, by-5)
	}
	// O navio sobre a rota, entre a primeira e a segunda ilha.
	if len(centers) > 1 {
		sx := (centers[0][0] + centers[1][0]) / 2
		sy := (centers[0][1]+centers[1][1])/2 - 14
		fmt.Fprintf(&sb, `<path d="M %.0f %.0f l 26 0 l -6 8 l -14 0 z" fill="#3d2f16"/>`+"\n", sx-13, sy)
		fmt.Fprintf(&sb, `<path d="M %.0f %.0f l 0 -20 l 13 20 z" fill="#f2e7c9" stroke="#3d2f16"/>`+"\n", sx, sy)
		fmt.Fprintf(&sb, `<path d="M %.0f %.0f l 0 -16 l -10 16 z" fill="#a4261f"/>`+"\n", sx-2, sy)
	}

	// Derroteiro ao pé da carta: os baixios mais perigosos.
	sb.WriteString(`<rect x="40" y="356" width="740" height="66" fill="#f2e7c9" fill-opacity="0.85" stroke="#6b5322" stroke-width="1.2"/>` + "\n")
	sb.WriteString(`<text x="56" y="376" font-family="Georgia, serif" font-size="12" letter-spacing="3" fill="#6b5322">DERROTEIRO — IDADE × SEVERIDADE</text>` + "\n")
	x := 56
	for i, d := range rep.Debts {
		if i >= 3 {
			break
		}
		fmt.Fprintf(&sb, `<circle cx="%d" cy="398" r="6" fill="%s"/>`+"\n", x+6, markerColors[d.Marker])
		fmt.Fprintf(&sb, `<text x="%d" y="402" font-family="Georgia, serif" font-size="12.5" fill="#3d2f16">%d. %s %s:%d · %d dias × %d = %d</text>`+"\n",
			x+18, i+1, d.Marker, html.EscapeString(d.File), d.Line, d.AgeDays, d.Weight, d.Score)
		x += 248
	}
	sb.WriteString(`<text x="410" y="440" text-anchor="middle" font-family="Georgia, serif" font-style="italic" font-size="11" fill="#8a6d3b">carta local · 127.0.0.1:4340 · nenhum código sai desta máquina</text>` + "\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
