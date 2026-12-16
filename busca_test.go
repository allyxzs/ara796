package main

import (
	"strings"
	"testing"
)

func contem(termos []string, alvo string) bool {
	for _, t := range termos {
		if t == alvo {
			return true
		}
	}
	return false
}

func TestTokenizarCamelSnakeAcentoCaixa(t *testing.T) {
	termos := Tokenizar("ValidarTokenSessão validar_token HTTPServer autenticação")
	for _, esperado := range []string{"validar", "token", "sessao", "validartokensessao", "validartoken", "http", "server", "autenticacao"} {
		if !contem(termos, esperado) {
			t.Errorf("Tokenizar não gerou %q em %v", esperado, termos)
		}
	}
}

func TestTokenizarIgnoraCurtosEPontuacao(t *testing.T) {
	termos := Tokenizar("a := b + cache.get(x)")
	if contem(termos, "a") || contem(termos, "b") {
		t.Errorf("termos de 1 letra deviam sair: %v", termos)
	}
	if !contem(termos, "cache") || !contem(termos, "get") {
		t.Errorf("faltou cache/get: %v", termos)
	}
}

func TestIndicePostingsLinhaETrecho(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	posts := idx.postings["validartoken"]
	if len(posts) == 0 {
		t.Fatal("índice sem postings para validartoken")
	}
	achouDef := false
	for _, p := range posts {
		if p.linha < 1 || p.trecho == "" {
			t.Errorf("posting incompleto: %+v", p)
		}
		if p.definicao && strings.Contains(p.trecho, "func ValidarToken") {
			achouDef = true
		}
	}
	if !achouDef {
		t.Error("definição func ValidarToken não marcada")
	}
	if idx.df["token"] < 5 {
		t.Errorf("df[token]=%d, esperado >=5", idx.df["token"])
	}
}

func TestRankingDefinicaoPrimeiro(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	res := idx.Buscar(InterpretarConsulta("validar token", "", ""))
	if len(res.Resultados) < 3 {
		t.Fatalf("poucos resultados: %d", len(res.Resultados))
	}
	if res.Resultados[0].Caminho != "src/auth/token.go" {
		t.Errorf("primeiro = %s, esperado src/auth/token.go (definição + nome)", res.Resultados[0].Caminho)
	}
	for i := 1; i < len(res.Resultados); i++ {
		if res.Resultados[i].Score > res.Resultados[i-1].Score {
			t.Error("resultados fora de ordem de score")
		}
	}
}

func TestMultiTermoAND(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	res := idx.Buscar(InterpretarConsulta("validar fatura", "", ""))
	if len(res.Resultados) != 0 {
		t.Errorf("AND validar+fatura devia ser vazio, veio %v", res.Resultados)
	}
	res = idx.Buscar(InterpretarConsulta("cache sessao", "", ""))
	if len(res.Resultados) == 0 {
		t.Error("cache+sessao devia achar algo")
	}
}

func TestFraseExataBonus(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	comFrase := idx.Buscar(InterpretarConsulta("\"token expirado\"", "", ""))
	if comFrase.Frase != "token expirado" {
		t.Errorf("frase interpretada = %q", comFrase.Frase)
	}
	if len(comFrase.Resultados) == 0 {
		t.Fatal("frase exata não achou nada")
	}
	semFrase := idx.Buscar(InterpretarConsulta("token expirado", "", ""))
	// mesmo arquivo no topo deve pontuar mais com a frase
	topo := comFrase.Resultados[0].Caminho
	for _, r := range semFrase.Resultados {
		if r.Caminho == topo && comFrase.Resultados[0].Score <= r.Score {
			t.Errorf("bônus de frase não aplicado: com %.3f sem %.3f", comFrase.Resultados[0].Score, r.Score)
		}
	}
}

func TestFiltrosLinguagemECaminho(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	py := idx.Buscar(InterpretarConsulta("cache", "python", ""))
	if len(py.Resultados) != 1 || py.Resultados[0].Caminho != "api/cache.py" {
		t.Errorf("filtro Python: %+v", py.Resultados)
	}
	src := idx.Buscar(InterpretarConsulta("token", "", "src/auth/"))
	for _, r := range src.Resultados {
		if !strings.HasPrefix(r.Caminho, "src/auth/") {
			t.Errorf("filtro de caminho vazou %s", r.Caminho)
		}
	}
	if len(src.Resultados) != 2 {
		t.Errorf("src/auth/ devia ter 2 arquivos com token, veio %d", len(src.Resultados))
	}
}

func TestBuscaVaziaETermoAusente(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	if r := idx.Buscar(InterpretarConsulta("", "", "")); len(r.Resultados) != 0 {
		t.Error("consulta vazia devia ser vazia")
	}
	if r := idx.Buscar(InterpretarConsulta("xilofonequantico", "", "")); len(r.Resultados) != 0 {
		t.Error("termo ausente devia ser vazio")
	}
	vazio := ConstruirIndice(nil)
	if r := vazio.Buscar(InterpretarConsulta("token", "", "")); len(r.Resultados) != 0 || r.TotalArquivos != 0 {
		t.Error("corpus vazio devia ser vazio")
	}
}

func TestAcentoNaConsulta(t *testing.T) {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	res := idx.Buscar(InterpretarConsulta("sessão", "", ""))
	if len(res.Resultados) == 0 {
		t.Error("consulta com acento não achou sessao")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if DemoTexto() != DemoTexto() {
		t.Error("demo não determinística")
	}
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Error("grafico não determinístico")
	}
	if !strings.Contains(g1, "src/auth/token.go") || !strings.HasPrefix(g1, "<svg") {
		t.Error("grafico sem o topo do ranking")
	}
	if !strings.Contains(DemoTexto(), "src/auth/token.go") {
		t.Error("demo sem token.go")
	}
}
