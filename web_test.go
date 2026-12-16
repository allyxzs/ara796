package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara796" || corpo["porta"] != float64(7960) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "src/auth/token.go") {
		t.Errorf("demo API: %d %s", rec.Code, rec.Body.String()[:120])
	}
}

func TestBuscarPOST(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/buscar",
		strings.NewReader(`{"consulta":"validar token","linguagem":"Go"}`))
	rotas().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("buscar %d", rec.Code)
	}
	var res ResultadoBusca
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Resultados) == 0 || res.Resultados[0].Caminho != "src/auth/token.go" {
		t.Errorf("POST buscar topo inesperado: %+v", res.Resultados)
	}
	for _, r := range res.Resultados {
		if r.Linguagem != "Go" {
			t.Errorf("filtro vazou %s", r.Linguagem)
		}
	}
}

func TestBuscarPOSTComArquivosProprios(t *testing.T) {
	rec := httptest.NewRecorder()
	corpo := `{"consulta":"banana","arquivos":[{"caminho":"x/y.go","linguagem":"Go","conteudo":"func Banana() {}\n"}]}`
	rotas().ServeHTTP(rec, httptest.NewRequest("POST", "/api/buscar", strings.NewReader(corpo)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "x/y.go") {
		t.Errorf("arquivos próprios: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPaginaMapaELupa(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 {
		t.Fatalf("página %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"ARA 796", "lupa", "Rua da Autenticação", "/api/buscar", "alfinete"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://") && !strings.Contains(html, "127.0.0.1") {
		// sem CDN: nenhum recurso externo
		if strings.Contains(html, "src=\"http") || strings.Contains(html, "href=\"http") {
			t.Error("página com recurso externo")
		}
	}
}

func TestBuscarMetodoErrado(t *testing.T) {
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, httptest.NewRequest("GET", "/api/buscar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/buscar = %d, esperado 405", rec.Code)
	}
}
