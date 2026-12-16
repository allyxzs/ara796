package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha o ranking da demo ("validar token") como alfinetes
// por quadra do mapa — determinístico byte a byte.
func GraficoSVG() string {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	res := idx.Buscar(InterpretarConsulta("validar token", "", ""))
	maximo := 0.0
	for _, r := range res.Resultados {
		if r.Score > maximo {
			maximo = r.Score
		}
	}
	altura := 96 + len(res.Resultados)*38
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="760" height="100%" fill="#efe6cf"/>` + "\n")
	// ruas do mapa ao fundo
	for x := 60; x < 760; x += 90 {
		fmt.Fprintf(&b, `<rect x="%d" y="0" width="10" height="%d" fill="#fffaf0"/>`+"\n", x, altura)
	}
	for y := 40; y < altura; y += 76 {
		fmt.Fprintf(&b, `<rect x="0" y="%d" width="760" height="10" fill="#fffaf0"/>`+"\n", y)
	}
	b.WriteString(`<text x="24" y="34" font-family="Georgia,serif" font-size="20" fill="#33302a">ARA 796 — ranking da demo: “validar token”</text>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="56" font-family="Georgia,serif" font-size="13" fill="#6d6350">índice invertido local · %d arquivos · %d termos · score TF-IDF + definição + nome + frase</text>`+"\n",
		res.TotalArquivos, res.TotalTermos)
	for i, r := range res.Resultados {
		y := 76 + i*38
		largura := 0
		if maximo > 0 {
			largura = int(r.Score / maximo * 300)
		}
		// alfinete
		fmt.Fprintf(&b, `<circle cx="34" cy="%d" r="9" fill="#c0392b"/><circle cx="34" cy="%d" r="3.5" fill="#fffaf0"/>`+"\n", y+10, y+10)
		fmt.Fprintf(&b, `<text x="52" y="%d" font-family="monospace" font-size="13" fill="#33302a">%s</text>`+"\n", y+15, html.EscapeString(r.Caminho))
		fmt.Fprintf(&b, `<rect x="330" y="%d" width="%d" height="18" fill="#2e6f6a"/>`+"\n", y, largura)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#33302a">%.3f [%s]</text>`+"\n",
			338+largura, y+15, r.Score, html.EscapeString(r.Linguagem))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
