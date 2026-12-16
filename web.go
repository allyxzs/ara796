package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara796", "versao": versao, "porta": porta, "nome": "Busca de Código"})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"agente": "ara796", "buscas": Demo()})
	})
	mux.HandleFunc("/api/buscar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Consulta  string    `json:"consulta"`
			Linguagem string    `json:"linguagem"`
			Caminho   string    `json:"caminho"`
			Arquivos  []Arquivo `json:"arquivos"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&corpo); err != nil {
			http.Error(w, "JSON inválido: {\"consulta\":\"...\"}", http.StatusBadRequest)
			return
		}
		arquivos := corpo.Arquivos
		if len(arquivos) == 0 {
			arquivos = CorpusDemo().Arquivos
		}
		idx := ConstruirIndice(arquivos)
		jsonOut(w, idx.Buscar(InterpretarConsulta(corpo.Consulta, corpo.Linguagem, corpo.Caminho)))
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 796 Busca de Código em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
