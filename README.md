# ARA 796 — Busca de Código

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo: lupa sobre mapa de cidade com alfinete">

> **Encontre em qualquer repo** — lupa de detetive sobre o mapa da cidade:
> cada arquivo é uma quadra, cada achado um alfinete espetado no mapa.

O ARA 796 monta um **índice invertido local** sobre um corpus de arquivos
(`{arquivos: [{caminho, linguagem, conteudo}]}`) e responde buscas com
ranking, sem mandar uma linha do seu código para a nuvem. Só biblioteca
padrão do Go, zero dependências, servidor só em `127.0.0.1:7960`.

## O que faz

- **Índice invertido**: termo → postings (arquivo, linha, trecho, é definição?).
- **Tokenização de identificadores**: `ValidarToken`, `validar_token`,
  `HTTPServer` e `autenticação` viram `validar`, `token`, `http`, `server`,
  `autenticacao` — caixa e acento não atrapalham, e o identificador inteiro
  (`validartoken`) também é indexado.
- **Ranking TF-IDF simplificado** com bônus: linha de **definição**
  (`func`/`def`/`class`/`function`/`type`…) vale mais, termo no **nome do
  arquivo** vale mais, **frase exata** entre aspas vale mais ainda.
- **Consulta multi-termo (AND)**: todos os termos precisam estar no arquivo.
- **Filtros** por linguagem (`--linguagem Go`) e por prefixo de caminho
  (`--caminho src/auth/` — o "bairro" do mapa).
- **UI-objeto**: mapa de cidade desenhado (ruas, quadras, parque, rio) com
  uma lupa grande sobre ele; os resultados viram alfinetes numerados nas
  quadras e uma lista de endereços com linha e trecho (★ = definição).

## Demo (saída real)

`./bin/ara796 demo` roda três buscas fixas sobre o repositório fictício de
`exemplo/repo.json` (10 arquivos Go/TypeScript/Python/Markdown). Trecho real
da primeira:

```text
ARA 796 — Busca de Código · demo (repositório fictício, 2026-12-16)
Índice invertido local: nenhum arquivo sai da máquina.

ARA 796 — Busca de Código (lupa sobre o mapa da cidade)
consulta "validar token" · termos validar + token · índice: 10 arquivos, 131 termos

📍 1. src/auth/token.go [Go] score 12.118
   ★ L6   type Token struct {
   ★ L12  func ValidarToken(t Token, agora time.Time) bool {
     L5   // Token é a credencial de sessão.
     L11  // ValidarToken confere assinatura e validade do token.
     L17  return false // token expirado

📍 2. web/login.ts [TypeScript] score 9.151
   ★ L2   export function validarToken(token: string): boolean {
```

A definição em `src/auth/token.go` lidera porque junta definição + termo no
nome do arquivo. As outras buscas da demo: `"token expirado"` (frase exata,
topo `api/autenticacao.py`, score 20.422) e `cache` filtrado em Python
(`api/cache.py`, score 11.997).

![print da interface: mapa de cidade com lupa e alfinetes](assets/print.png)

![gráfico do ranking da demo](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. O lançador compila na primeira vez:

```sh
./bin/ara796 demo
./bin/ara796 buscar exemplo/repo.json "validar token"
./bin/ara796 buscar exemplo/repo.json "cache" --linguagem Python
./bin/ara796 buscar exemplo/repo.json '"token expirado"' --caminho src/ --json
./bin/ara796 grafico assets/grafico.svg
./bin/ara796 serve          # http://127.0.0.1:7960
./bin/ara796 --version
```

Para buscar no seu repo, monte um JSON no formato de `exemplo/repo.json`:
`{"arquivos": [{"caminho": "src/main.go", "linguagem": "Go", "conteudo": "..."}]}`.

## API (só localhost)

| Rota | Descrição |
|---|---|
| `GET /` | página-mapa com lupa, formulário e alfinetes |
| `GET /api/health` | `{"ok":true,"agente":"ara796","porta":7960,...}` |
| `GET /api/demo` | as três buscas da demo em JSON |
| `POST /api/buscar` | `{"consulta":"validar token","linguagem":"Go","caminho":"src/"}` sobre o corpus da demo; aceite também `"arquivos":[...]` para buscar no seu corpus |

## Testes

```sh
make check   # vet + testes + grafico (diff) + demo + busca no exemplo
make test    # só vet + testes
make assets  # regenera print.png e demo.gif (PIL)
```

16 testes Go cobrem tokenização (camelCase/snake_case/acento/caixa), postings
do índice, ranking com definição primeiro, AND multi-termo, bônus de frase
exata, filtros de linguagem/caminho, busca vazia, determinismo de demo e
gráfico, e o servidor (health/demo/POST/página).

## Privacidade

Tudo roda na sua máquina: sem rede externa, sem CDN, sem telemetria. O
servidor escuta apenas em `127.0.0.1:7960` e o índice vive só em memória.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
