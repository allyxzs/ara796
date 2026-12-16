package main

// CorpusDemo é o repositório fictício determinístico da demo — o mesmo
// conteúdo de exemplo/repo.json. Nada aqui é código real de ninguém.
func CorpusDemo() Corpus {
	return Corpus{Arquivos: []Arquivo{
		{Caminho: "src/auth/token.go", Linguagem: "Go", Conteudo: `package auth

import "time"

// Token é a credencial de sessão.
type Token struct {
	Valor    string
	ExpiraEm time.Time
}

// ValidarToken confere assinatura e validade do token.
func ValidarToken(t Token, agora time.Time) bool {
	if t.Valor == "" {
		return false
	}
	if agora.After(t.ExpiraEm) {
		return false // token expirado
	}
	return assinaturaConfere(t.Valor)
}

func assinaturaConfere(valor string) bool { return len(valor) > 8 }
`},
		{Caminho: "src/auth/sessao.go", Linguagem: "Go", Conteudo: `package auth

import "time"

// AbrirSessao valida o token e guarda a sessão no cache.
func AbrirSessao(t Token) bool {
	if !ValidarToken(t, time.Now()) {
		return false
	}
	GuardarNoCache("sessao:"+t.Valor, true)
	return ValidarToken(t, time.Now())
}
`},
		{Caminho: "src/cache/cache.go", Linguagem: "Go", Conteudo: `package cache

// Cache guarda valores em memória com expiração.
type Cache struct {
	itens map[string]any
}

// GuardarNoCache grava um valor; token de sessão também passa por aqui.
func GuardarNoCache(chave string, valor any) {
	_ = chave
	_ = valor
}

// BuscarNoCache lê um valor do cache.
func BuscarNoCache(chave string) (any, bool) { return nil, false }
`},
		{Caminho: "web/login.ts", Linguagem: "TypeScript", Conteudo: `// Tela de login: valida o token antes de entrar.
export function validarToken(token: string): boolean {
  if (!token) return false;
  const expirado = decodificar(token).exp < Date.now();
  if (expirado) {
    mostrarAviso("token expirado, entre de novo");
    return false;
  }
  return true;
}

function decodificar(token: string) { return JSON.parse(atob(token)); }
`},
		{Caminho: "web/sessao.ts", Linguagem: "TypeScript", Conteudo: `import { validarToken } from "./login";

export function sessaoAtiva(): boolean {
  const token = localStorage.getItem("token") ?? "";
  return validarToken(token);
}
`},
		{Caminho: "api/autenticacao.py", Linguagem: "Python", Conteudo: `"""Autenticação da API."""


def validar_token(token: str) -> bool:
    """Confere se o token é válido e não está expirado."""
    if not token:
        return False
    if token_expirado(token):
        return False
    return True


def token_expirado(token: str) -> bool:
    return False
`},
		{Caminho: "api/cache.py", Linguagem: "Python", Conteudo: `"""Cache simples em memória."""

_cache = {}


def guardar_no_cache(chave, valor):
    _cache[chave] = valor


def buscar_no_cache(chave):
    return _cache.get(chave)
`},
		{Caminho: "src/pagamentos/fatura.go", Linguagem: "Go", Conteudo: `package pagamentos

// Fatura é a cobrança mensal do cliente.
type Fatura struct {
	ValorCentavos int
	Paga          bool
}

// EmitirFatura cria a fatura do mês.
func EmitirFatura(valor int) Fatura {
	return Fatura{ValorCentavos: valor}
}
`},
		{Caminho: "tests/token_test.go", Linguagem: "Go", Conteudo: `package auth

import "testing"

func TestValidarTokenExpirado(t *testing.T) {
	if ValidarToken(Token{}, agoraFixo()) {
		t.Fatal("token vazio não pode validar")
	}
}
`},
		{Caminho: "docs/guia.md", Linguagem: "Markdown", Conteudo: `# Guia de autenticação

Para entrar, o cliente envia o token; o servidor deve validar token
e sessão antes de responder. Token expirado recebe 401.
Veja também o cache de sessão para não validar a cada pedido.
`},
	}}
}

// Demo roda consultas fixas sobre o corpus de exemplo.
func Demo() []ResultadoBusca {
	idx := ConstruirIndice(CorpusDemo().Arquivos)
	return []ResultadoBusca{
		idx.Buscar(InterpretarConsulta("validar token", "", "")),
		idx.Buscar(InterpretarConsulta("\"token expirado\"", "", "")),
		idx.Buscar(InterpretarConsulta("cache", "Python", "")),
	}
}

// DemoTexto é a saída determinística do comando demo.
func DemoTexto() string {
	s := "ARA 796 — Busca de Código · demo (repositório fictício, 2026-12-16)\n" +
		"Índice invertido local: nenhum arquivo sai da máquina.\n"
	for _, r := range Demo() {
		s += "\n" + r.ResumoTexto()
	}
	return s
}
