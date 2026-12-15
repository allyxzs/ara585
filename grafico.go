package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, a ocupação dos roteiros e
// da hospedagem da demo, como tábuas pintadas da placa da fazenda.
func GraficoSVG() string {
	r, _ := Analisar(FazendaDemo(), DataDemo)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Ocupação da demo do ARA 585">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f3ead2"/>` + "\n")
	for y := 0; y < 460; y += 58 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="820" y2="%d" stroke="#e2d3ac" stroke-width="3"/>`+"\n", y, y)
	}
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#4a3419">ARA 585 — Turismo Rural</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#7a5c33">Ocupação dos roteiros · dados fictícios da demo</text>` + "\n")
	y := 96
	for _, rot := range r.Roteiros {
		cor := "#5b7d2a"
		if rot.Lotado {
			cor = "#b3402e"
		}
		largura := int(rot.Ocupacao / 100 * 380)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#4a3419">%s</text>`+"\n", y+14, rot.Nome)
		fmt.Fprintf(&b, `<rect x="320" y="%d" width="380" height="16" rx="4" fill="#e7ddc4"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="320" y="%d" width="%d" height="16" rx="4" fill="%s"/>`+"\n", y, largura, cor)
		rotulo := fmt.Sprintf("%.1f%%", rot.Ocupacao)
		if rot.Lotado {
			rotulo += " lotado"
		}
		fmt.Fprintf(&b, `<text x="712" y="%d" font-family="Georgia,serif" font-size="13" fill="%s">%s</text>`+"\n", y+14, cor, rotulo)
		y += 34
	}
	y += 14
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="17" fill="#4a3419">Ocupação da hospedagem (noites do mês)</text>`+"\n", y)
	y += 16
	for _, h := range r.Hospedagem {
		largura := int(h.Ocupacao / 100 * 380)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#4a3419">%s</text>`+"\n", y+14, h.Nome)
		fmt.Fprintf(&b, `<rect x="320" y="%d" width="380" height="16" rx="8" fill="#e7ddc4"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="320" y="%d" width="%d" height="16" rx="8" fill="#8a5a2b"/>`+"\n", y, largura)
		fmt.Fprintf(&b, `<text x="712" y="%d" font-family="Georgia,serif" font-size="13" fill="#4a3419">%.1f%%</text>`+"\n", y+14, h.Ocupacao)
		y += 34
	}
	b.WriteString(`<text x="40" y="440" font-family="Georgia,serif" font-size="12" fill="#8a7a5c">Gráfico gerado pelo próprio ARA 585 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
