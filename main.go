package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"
const porta = 7960

func uso() {
	fmt.Print(`ARA 796 — Busca de Código (lupa de detetive sobre o mapa da cidade)
Encontre em qualquer repo: índice invertido local, ranking e filtros.
Nada sai da máquina.

Uso:
  ara796 demo                              buscas determinísticas de exemplo
  ara796 buscar exemplo/repo.json "validar token" [--linguagem Go] [--caminho src/] [--json]
  ara796 grafico [arquivo]                 gera assets/grafico.svg (ou stdout)
  ara796 serve                             interface web em http://127.0.0.1:7960
  ara796 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara796", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(DemoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "buscar":
		if err := comandoBuscar(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}

func comandoBuscar(args []string) error {
	var posicionais []string
	linguagem, caminho := "", ""
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--linguagem":
			if i+1 >= len(args) {
				return fmt.Errorf("--linguagem pede um valor")
			}
			i++
			linguagem = args[i]
		case "--caminho":
			if i+1 >= len(args) {
				return fmt.Errorf("--caminho pede um valor")
			}
			i++
			caminho = args[i]
		default:
			posicionais = append(posicionais, args[i])
		}
	}
	if len(posicionais) < 2 {
		return fmt.Errorf("uso: ara796 buscar <repo.json> \"consulta\" [--linguagem X] [--caminho prefixo] [--json]")
	}
	dados, err := os.ReadFile(posicionais[0])
	if err != nil {
		return err
	}
	var corpus Corpus
	if err := json.Unmarshal(dados, &corpus); err != nil {
		return fmt.Errorf("JSON inválido (esperado {\"arquivos\":[...]}): %w", err)
	}
	consulta := strings.Join(posicionais[1:], " ")
	idx := ConstruirIndice(corpus.Arquivos)
	res := idx.Buscar(InterpretarConsulta(consulta, linguagem, caminho))
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	}
	fmt.Print(res.ResumoTexto())
	return nil
}
