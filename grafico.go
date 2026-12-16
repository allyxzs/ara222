package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG: dias sem contato (barra) vs. cadência desejada (marca),
// por urgência, em azul profundo com neon azul. Determinístico.
func graficoSVG() string {
	a := demoAnalise()
	const largura, altura = 960, 500
	maxDias := 1
	for _, m := range a.Amigos {
		if m.DiasDesdeContato > maxDias {
			maxDias = m.DiasDesdeContato
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Dias sem contato versus cadência dos amigos da demo">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="960" height="500" fill="#04102e"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="932" height="472" rx="22" fill="#071a44" stroke="#1d4ed8" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="480" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="26" fill="#eaf2ff">ARA 222 — Amizades à Distância</text>` + "\n")
	fmt.Fprintf(&b, `<text x="480" y="78" text-anchor="middle" font-family="monospace" font-size="13" fill="#9db9e8">dias sem contato (barra) × cadência desejada (marca) · referência %s em %s · placar %d/100</text>`+"\n",
		a.Referencia, html.EscapeString(a.SuaCidade), a.Placar.PontuacaoMedia)
	x0, x1 := 210.0, 800.0
	for i, m := range a.Amigos {
		y := 116 + i*56
		cor := "#38bdf8"
		if m.Status == "atrasado" {
			cor = "#f59e0b"
		} else if m.Status == "muito atrasado" {
			cor = "#fb7185"
		} else if m.Status == "vence hoje" {
			cor = "#a78bfa"
		}
		larg := (x1 - x0) * float64(m.DiasDesdeContato) / float64(maxDias)
		marca := x0 + (x1-x0)*float64(m.CadenciaDias)/float64(maxDias)
		fmt.Fprintf(&b, `<text x="196" y="%d" text-anchor="end" font-family="monospace" font-size="14" fill="#eaf2ff">%s · %s</text>`+"\n",
			y+5, html.EscapeString(m.Nome), html.EscapeString(m.Cidade))
		fmt.Fprintf(&b, `<rect x="%.0f" y="%d" width="%.0f" height="22" rx="11" fill="#0b2a66"/>`+"\n", x0, y-11, x1-x0)
		fmt.Fprintf(&b, `<rect x="%.0f" y="%d" width="%.0f" height="22" rx="11" fill="%s"/>`+"\n", x0, y-11, larg, cor)
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%d" x2="%.0f" y2="%d" stroke="#eaf2ff" stroke-width="3"/>`+"\n", marca, y-16, marca, y+16)
		fmt.Fprintf(&b, `<text x="812" y="%d" font-family="monospace" font-size="13" fill="#9db9e8">%dd / %dd · %s</text>`+"\n",
			y+5, m.DiasDesdeContato, m.CadenciaDias, html.EscapeString(m.Status))
	}
	b.WriteString(`<text x="480" y="466" text-anchor="middle" font-family="monospace" font-size="12" fill="#7ea6e0">barra além da marca = ritual atrasado · janela social 9h–21h dos dois lados</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
