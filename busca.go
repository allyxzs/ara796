package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

// Arquivo é um documento do corpus local pesquisável.
type Arquivo struct {
	Caminho   string `json:"caminho"`
	Linguagem string `json:"linguagem"`
	Conteudo  string `json:"conteudo"`
}

// Corpus é o formato de exemplo/repo.json.
type Corpus struct {
	Arquivos []Arquivo `json:"arquivos"`
}

// Ocorrencia é um posting: onde um termo aparece.
type Ocorrencia struct {
	Linha     int      `json:"linha"`
	Trecho    string   `json:"trecho"`
	Definicao bool     `json:"definicao"`
	Termos    []string `json:"termos"`
}

// Resultado é um arquivo ranqueado.
type Resultado struct {
	Caminho     string       `json:"caminho"`
	Linguagem   string       `json:"linguagem"`
	Score       float64      `json:"score"`
	Ocorrencias []Ocorrencia `json:"ocorrencias"`
}

// ResultadoBusca é a resposta completa de uma consulta.
type ResultadoBusca struct {
	Consulta      string      `json:"consulta"`
	Termos        []string    `json:"termos"`
	Frase         string      `json:"frase,omitempty"`
	TotalArquivos int         `json:"totalArquivos"`
	TotalTermos   int         `json:"totalTermos"`
	Resultados    []Resultado `json:"resultados"`
}

// posting interno do índice invertido.
type posting struct {
	arquivo   int
	linha     int
	trecho    string
	definicao bool
}

// Indice é o índice invertido local: termo -> postings.
type Indice struct {
	arquivos []Arquivo
	postings map[string][]posting
	df       map[string]int // em quantos arquivos o termo aparece
}

// semAcento remove diacríticos comuns do português e baixa a caixa.
func semAcento(s string) string {
	repl := map[rune]rune{
		'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
		'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
		'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
		'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
		'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
		'ç': 'c', 'ñ': 'n',
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if v, ok := repl[r]; ok {
			r = v
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Tokenizar quebra identificadores camelCase/snake_case/kebab e texto livre
// em termos normalizados (minúsculas, sem acento). Também emite o
// identificador inteiro concatenado, para "validarToken" casar com a
// consulta "validartoken" e com "validar token".
func Tokenizar(texto string) []string {
	var termos []string
	vistos := map[string]bool{}
	emitir := func(t string) {
		if len(t) >= 2 && !vistos[t] {
			vistos[t] = true
			termos = append(termos, t)
		}
	}
	// palavras brutas: sequências de letras/dígitos/_/-
	var palavra []rune
	flush := func() {
		if len(palavra) == 0 {
			return
		}
		bruta := string(palavra)
		palavra = palavra[:0]
		partes := quebrarIdentificador(bruta)
		for _, p := range partes {
			emitir(semAcento(p))
		}
		if len(partes) > 1 {
			emitir(semAcento(strings.Join(partes, "")))
		}
	}
	for _, r := range texto {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			palavra = append(palavra, r)
		} else {
			flush()
		}
	}
	flush()
	return termos
}

// quebrarIdentificador separa por _, - e transições de caixa/dígito.
func quebrarIdentificador(s string) []string {
	var partes []string
	var atual []rune
	runas := []rune(s)
	flush := func() {
		if len(atual) > 0 {
			partes = append(partes, string(atual))
			atual = atual[:0]
		}
	}
	for i, r := range runas {
		if r == '_' || r == '-' {
			flush()
			continue
		}
		if len(atual) > 0 {
			ant := atual[len(atual)-1]
			// minúscula/dígito -> Maiúscula : validar|Token
			// Maiúscula -> Maiúscula+minúscula : HTTP|Server
			proxMinuscula := i+1 < len(runas) && unicode.IsLower(runas[i+1])
			if unicode.IsUpper(r) && (unicode.IsLower(ant) || unicode.IsDigit(ant) ||
				(unicode.IsUpper(ant) && proxMinuscula)) {
				flush()
			}
		}
		atual = append(atual, r)
	}
	flush()
	return partes
}

var marcadoresDefinicao = []string{
	"func ", "def ", "class ", "function ", "interface ", "struct ",
	"type ", "fn ", "fun ", "sub ", "proc ",
}

// ehDefinicao diz se a linha define algo (func/def/class/...).
func ehDefinicao(linha string) bool {
	t := strings.TrimSpace(semAcento(linha))
	for _, m := range marcadoresDefinicao {
		if strings.HasPrefix(t, m) || strings.Contains(t, " "+m) {
			return true
		}
	}
	return false
}

// ConstruirIndice monta o índice invertido sobre o corpus.
func ConstruirIndice(arquivos []Arquivo) *Indice {
	idx := &Indice{
		arquivos: arquivos,
		postings: map[string][]posting{},
		df:       map[string]int{},
	}
	for ai, arq := range arquivos {
		termosNoArquivo := map[string]bool{}
		linhas := strings.Split(arq.Conteudo, "\n")
		for li, linha := range linhas {
			def := ehDefinicao(linha)
			trecho := strings.TrimSpace(linha)
			if len([]rune(trecho)) > 140 {
				trecho = string([]rune(trecho)[:140]) + "…"
			}
			for _, termo := range Tokenizar(linha) {
				idx.postings[termo] = append(idx.postings[termo], posting{
					arquivo: ai, linha: li + 1, trecho: trecho, definicao: def,
				})
				termosNoArquivo[termo] = true
			}
		}
		for termo := range termosNoArquivo {
			idx.df[termo]++
		}
	}
	return idx
}

// Consulta é uma busca já interpretada.
type Consulta struct {
	Texto     string
	Termos    []string
	Frase     string // trecho entre aspas, normalizado
	Linguagem string
	Caminho   string // prefixo
}

// InterpretarConsulta extrai frase entre aspas e termos (AND).
func InterpretarConsulta(texto, linguagem, caminho string) Consulta {
	c := Consulta{Texto: texto, Linguagem: linguagem, Caminho: caminho}
	restante := texto
	if i := strings.Index(texto, "\""); i >= 0 {
		if j := strings.Index(texto[i+1:], "\""); j >= 0 {
			fraseBruta := texto[i+1 : i+1+j]
			c.Frase = strings.Join(Tokenizar(fraseBruta), " ")
			restante = texto[:i] + " " + fraseBruta + " " + texto[i+1+j+1:]
		}
	}
	c.Termos = Tokenizar(restante)
	return c
}

// Buscar roda a consulta: AND entre termos, filtros de linguagem e de
// prefixo de caminho, ranking TF-IDF simplificado com bônus de definição,
// de nome de arquivo e de frase exata.
func (idx *Indice) Buscar(c Consulta) ResultadoBusca {
	res := ResultadoBusca{
		Consulta: c.Texto, Termos: c.Termos, Frase: c.Frase,
		TotalArquivos: len(idx.arquivos), TotalTermos: len(idx.postings),
		Resultados: []Resultado{},
	}
	if len(c.Termos) == 0 || len(idx.arquivos) == 0 {
		return res
	}
	// candidatos: arquivos que contêm TODOS os termos (AND)
	type acumulado struct {
		score float64
		ocorr map[int]*Ocorrencia // por linha
	}
	porArquivo := map[int]*acumulado{}
	termosPorArquivo := map[int]map[string]bool{}
	n := float64(len(idx.arquivos))
	for _, termo := range c.Termos {
		posts := idx.postings[termo]
		if len(posts) == 0 {
			return res // AND: termo ausente zera a busca
		}
		idf := math.Log(1 + n/float64(idx.df[termo]))
		tfPorArquivo := map[int]int{}
		for _, p := range posts {
			tfPorArquivo[p.arquivo]++
		}
		for ai, tf := range tfPorArquivo {
			ac := porArquivo[ai]
			if ac == nil {
				ac = &acumulado{ocorr: map[int]*Ocorrencia{}}
				porArquivo[ai] = ac
				termosPorArquivo[ai] = map[string]bool{}
			}
			ac.score += (1 + math.Log(float64(tf))) * idf
			termosPorArquivo[ai][termo] = true
		}
		for _, p := range posts {
			ac := porArquivo[p.arquivo]
			oc := ac.ocorr[p.linha]
			if oc == nil {
				oc = &Ocorrencia{Linha: p.linha, Trecho: p.trecho, Definicao: p.definicao}
				ac.ocorr[p.linha] = oc
			}
			if p.definicao {
				oc.Definicao = true
			}
			ja := false
			for _, t := range oc.Termos {
				if t == termo {
					ja = true
				}
			}
			if !ja {
				oc.Termos = append(oc.Termos, termo)
			}
		}
	}
	for ai, ac := range porArquivo {
		if len(termosPorArquivo[ai]) < len(c.Termos) {
			continue
		}
		arq := idx.arquivos[ai]
		if c.Linguagem != "" && semAcento(arq.Linguagem) != semAcento(c.Linguagem) {
			continue
		}
		if c.Caminho != "" && !strings.HasPrefix(arq.Caminho, c.Caminho) {
			continue
		}
		score := ac.score
		// bônus: definição e nome do arquivo e frase exata
		nomeTermos := map[string]bool{}
		for _, t := range Tokenizar(arq.Caminho) {
			nomeTermos[t] = true
		}
		for _, termo := range c.Termos {
			if nomeTermos[termo] {
				score += 2.5
			}
		}
		ocorrs := make([]Ocorrencia, 0, len(ac.ocorr))
		defs := 0
		for _, oc := range ac.ocorr {
			if oc.Definicao {
				defs++
			}
			if c.Frase != "" && strings.Contains(strings.Join(Tokenizar(oc.Trecho), " "), c.Frase) {
				score += 5
			}
			sort.Strings(oc.Termos)
			ocorrs = append(ocorrs, *oc)
		}
		if defs > 3 {
			defs = 3
		}
		score += float64(defs) * 3
		sort.Slice(ocorrs, func(i, j int) bool {
			if ocorrs[i].Definicao != ocorrs[j].Definicao {
				return ocorrs[i].Definicao
			}
			return ocorrs[i].Linha < ocorrs[j].Linha
		})
		if len(ocorrs) > 8 {
			ocorrs = ocorrs[:8]
		}
		res.Resultados = append(res.Resultados, Resultado{
			Caminho: arq.Caminho, Linguagem: arq.Linguagem,
			Score: math.Round(score*1000) / 1000, Ocorrencias: ocorrs,
		})
	}
	sort.Slice(res.Resultados, func(i, j int) bool {
		if res.Resultados[i].Score != res.Resultados[j].Score {
			return res.Resultados[i].Score > res.Resultados[j].Score
		}
		return res.Resultados[i].Caminho < res.Resultados[j].Caminho
	})
	return res
}

// ResumoTexto formata a busca para o terminal, como endereços no mapa.
func (r ResultadoBusca) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 796 — Busca de Código (lupa sobre o mapa da cidade)\n")
	fmt.Fprintf(&b, "consulta %q · termos %s · índice: %d arquivos, %d termos\n",
		r.Consulta, strings.Join(r.Termos, " + "), r.TotalArquivos, r.TotalTermos)
	if r.Frase != "" {
		fmt.Fprintf(&b, "frase exata: %q\n", r.Frase)
	}
	if len(r.Resultados) == 0 {
		b.WriteString("nenhum alfinete no mapa: nada encontrado.\n")
		return b.String()
	}
	for i, res := range r.Resultados {
		fmt.Fprintf(&b, "\n📍 %d. %s [%s] score %.3f\n", i+1, res.Caminho, res.Linguagem, res.Score)
		for _, oc := range res.Ocorrencias {
			marca := "  "
			if oc.Definicao {
				marca = "★ "
			}
			fmt.Fprintf(&b, "   %sL%-3d %s\n", marca, oc.Linha, oc.Trecho)
		}
	}
	return b.String()
}
