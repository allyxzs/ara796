package main

// PaginaHTML é o mapa de cidade dobrado sobre a mesa: ruas, quadras,
// rio e parque desenhados em SVG inline, uma lupa grande de detetive
// sobre o mapa e os resultados como alfinetes espetados nas quadras.
func PaginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 796 — Busca de Código</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;background:#5b4a35;font-family:Georgia,serif;color:#33302a}
  .mesa{max-width:1180px;margin:0 auto;padding:22px 18px 40px}
  h1{color:#f3e9d2;font-size:30px;margin:4px 0 2px}
  .sub{color:#d8c9a8;margin:0 0 16px;font-style:italic}
  .mapa-wrap{position:relative;background:#efe6cf;border:6px solid #e2d5b5;
    box-shadow:0 14px 34px rgba(0,0,0,.45);border-radius:4px;overflow:hidden}
  .mapa-wrap svg{display:block;width:100%;height:auto}
  /* a lupa grande sobre o mapa */
  .lupa{position:absolute;right:6%;top:8%;width:230px;height:230px;pointer-events:none;
    transition:transform .6s ease}
  .lupa .vidro{position:absolute;inset:0;border-radius:50%;
    border:16px solid #8a6d3b;background:rgba(190,220,225,.28);
    box-shadow:inset 0 0 0 4px #6d5527, 0 10px 22px rgba(0,0,0,.35)}
  .lupa .vidro::after{content:"";position:absolute;left:34px;top:26px;width:74px;height:34px;
    border-radius:50%;background:rgba(255,255,255,.45);transform:rotate(-32deg)}
  .lupa .cabo{position:absolute;right:-58px;bottom:-58px;width:110px;height:26px;
    background:#6d4c2f;border-radius:13px;transform:rotate(45deg);
    box-shadow:0 6px 12px rgba(0,0,0,.35)}
  .alfinete{position:absolute;width:22px;height:22px;margin:-20px 0 0 -11px;cursor:pointer}
  .alfinete i{display:block;width:20px;height:20px;border-radius:50% 50% 50% 0;
    background:#c0392b;transform:rotate(-45deg);border:2px solid #7e241a;
    box-shadow:2px 3px 5px rgba(0,0,0,.4)}
  .alfinete b{position:absolute;left:6px;top:3px;color:#fff;font-size:11px;font-family:monospace}
  .painel{margin-top:18px;background:#f7efda;border:2px solid #cdbd94;border-radius:6px;
    padding:16px 18px;box-shadow:0 8px 20px rgba(0,0,0,.35)}
  form{display:flex;gap:10px;flex-wrap:wrap;align-items:end}
  label{font-size:13px;color:#6d6350;display:block;margin-bottom:4px}
  input,select{font-family:monospace;font-size:16px;padding:9px 11px;border:2px solid #b3a37e;
    border-radius:4px;background:#fffdf4;color:#33302a}
  #consulta{flex:1;min-width:240px}
  button{font-family:Georgia,serif;font-size:16px;padding:10px 20px;border:0;border-radius:4px;
    background:#2e6f6a;color:#f7efda;cursor:pointer}
  button:hover{background:#255a56}
  .dica{font-size:13px;color:#6d6350;margin:10px 0 0}
  #enderecos{margin-top:14px}
  .endereco{border-top:1px dashed #b3a37e;padding:10px 2px}
  .endereco .rua{font-family:monospace;font-weight:bold}
  .endereco .score{color:#2e6f6a;font-family:monospace;font-size:13px}
  .endereco pre{margin:6px 0 0;background:#fffdf4;border:1px solid #ddd0ac;border-radius:4px;
    padding:8px 10px;font-size:13px;overflow-x:auto;white-space:pre-wrap}
  .def{color:#c0392b;font-weight:bold}
</style></head><body>
<div class="mesa">
  <h1>ARA 796 — Busca de Código</h1>
  <p class="sub">lupa de detetive sobre o mapa da cidade: cada arquivo é uma quadra, cada achado um alfinete. Índice local, nada sai da máquina.</p>
  <div class="mapa-wrap" id="mapa">
    <svg viewBox="0 0 1120 560" role="img" aria-label="Mapa de cidade com ruas e quadras">
      <rect width="1120" height="560" fill="#efe6cf"/>
      <!-- quadras -->
      <g fill="#e3d3a8" stroke="#cdbd94">
        <rect x="30" y="30" width="200" height="130"/><rect x="270" y="30" width="240" height="130"/>
        <rect x="550" y="30" width="180" height="130"/><rect x="770" y="30" width="320" height="130"/>
        <rect x="30" y="200" width="200" height="150"/><rect x="270" y="200" width="240" height="150"/>
        <rect x="770" y="200" width="150" height="150"/><rect x="960" y="200" width="130" height="150"/>
        <rect x="30" y="390" width="240" height="140"/><rect x="310" y="390" width="200" height="140"/>
        <rect x="770" y="390" width="320" height="140"/>
      </g>
      <!-- telhados dentro das quadras -->
      <g fill="#d8bf8e">
        <rect x="52" y="52" width="60" height="40"/><rect x="130" y="86" width="74" height="48"/>
        <rect x="300" y="54" width="88" height="52"/><rect x="420" y="92" width="60" height="42"/>
        <rect x="580" y="56" width="64" height="44"/><rect x="810" y="52" width="96" height="54"/>
        <rect x="950" y="88" width="80" height="46"/><rect x="58" y="228" width="70" height="52"/>
        <rect x="310" y="232" width="84" height="56"/><rect x="800" y="230" width="70" height="50"/>
        <rect x="64" y="420" width="92" height="54"/><rect x="348" y="424" width="76" height="50"/>
        <rect x="820" y="420" width="104" height="56"/>
      </g>
      <!-- parque -->
      <rect x="550" y="200" width="180" height="150" fill="#b7c98f" stroke="#93a86d"/>
      <g fill="#7d9b57"><circle cx="600" cy="250" r="22"/><circle cx="665" cy="300" r="26"/>
      <circle cx="620" cy="322" r="17"/><circle cx="690" cy="238" r="15"/></g>
      <!-- rio -->
      <path d="M0,545 C240,500 420,560 640,520 C840,485 980,540 1120,505 L1120,560 L0,560 Z" fill="#9fc3c9"/>
      <!-- ruas -->
      <g fill="#fffaf0">
        <rect x="238" y="0" width="26" height="560"/><rect x="518" y="0" width="26" height="560"/>
        <rect x="738" y="0" width="26" height="560"/><rect x="928" y="200" width="24" height="160"/>
        <rect x="0" y="168" width="1120" height="26"/><rect x="0" y="358" width="1120" height="26"/>
      </g>
      <g stroke="#c9b586" stroke-dasharray="14 12" stroke-width="3">
        <line x1="251" y1="0" x2="251" y2="560"/><line x1="531" y1="0" x2="531" y2="560"/>
        <line x1="751" y1="0" x2="751" y2="560"/><line x1="0" y1="181" x2="1120" y2="181"/>
        <line x1="0" y1="371" x2="1120" y2="371"/>
      </g>
      <g font-family="Georgia,serif" font-size="15" fill="#8a7a55" font-style="italic">
        <text x="262" y="160">Rua da Autenticação</text>
        <text x="770" y="160">Av. do Cache</text>
        <text x="556" y="222">Parque da Sessão</text>
        <text x="40" y="352">Rua dos Pagamentos</text>
        <text x="820" y="352">Travessa dos Testes</text>
      </g>
    </svg>
    <div class="lupa" id="lupa"><div class="vidro"></div><div class="cabo"></div></div>
  </div>
  <div class="painel">
    <form id="form">
      <div style="flex:1;min-width:240px"><label for="consulta">o que você procura na cidade?</label>
      <input id="consulta" value="validar token" autocomplete="off"></div>
      <div><label for="linguagem">linguagem</label>
      <select id="linguagem"><option value="">todas</option><option>Go</option>
      <option>TypeScript</option><option>Python</option><option>Markdown</option></select></div>
      <div><label for="caminho">bairro (prefixo de caminho)</label>
      <input id="caminho" placeholder="src/" size="10"></div>
      <button type="submit">Espetar alfinetes</button>
    </form>
    <p class="dica">Vários termos = todos precisam aparecer (AND). Frase exata entre aspas ganha bônus: "token expirado". ★ marca definição (func/def/class). Busca sobre o repositório fictício da demo, via <code>POST /api/buscar</code>.</p>
    <div id="enderecos"></div>
  </div>
</div>
<script>
var mapa = document.getElementById('mapa');
var lupa = document.getElementById('lupa');
function posicao(caminho){
  var h = 0;
  for (var i = 0; i < caminho.length; i++) h = (h * 31 + caminho.charCodeAt(i)) >>> 0;
  return {x: 6 + (h % 82), y: 10 + ((h >> 7) % 68)};
}
function esc(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;');}
async function buscar(ev){
  if (ev) ev.preventDefault();
  var corpo = {
    consulta: document.getElementById('consulta').value,
    linguagem: document.getElementById('linguagem').value,
    caminho: document.getElementById('caminho').value
  };
  var r = await fetch('/api/buscar', {method:'POST',
    headers:{'Content-Type':'application/json'}, body: JSON.stringify(corpo)});
  var dados = await r.json();
  mapa.querySelectorAll('.alfinete').forEach(function(el){ el.remove(); });
  var html = '<p class="dica">índice: ' + dados.totalArquivos + ' arquivos, ' +
    dados.totalTermos + ' termos · ' + dados.resultados.length + ' endereço(s)</p>';
  dados.resultados.forEach(function(res, i){
    var p = posicao(res.caminho);
    var pin = document.createElement('div');
    pin.className = 'alfinete';
    pin.style.left = p.x + '%'; pin.style.top = p.y + '%';
    pin.title = res.caminho;
    pin.innerHTML = '<i></i><b>' + (i + 1) + '</b>';
    mapa.appendChild(pin);
    html += '<div class="endereco"><span class="rua">📍 ' + (i + 1) + '. ' +
      esc(res.caminho) + '</span> <span class="score">[' + esc(res.linguagem) +
      '] score ' + res.score.toFixed(3) + '</span><pre>';
    res.ocorrencias.forEach(function(oc){
      html += (oc.definicao ? '<span class="def">★</span> ' : '  ') +
        'L' + oc.linha + '  ' + esc(oc.trecho) + '\n';
    });
    html += '</pre></div>';
  });
  if (!dados.resultados.length) html += '<p>Nenhum alfinete: nada encontrado nesta cidade.</p>';
  document.getElementById('enderecos').innerHTML = html;
  lupa.style.transform = 'translate(' + (dados.resultados.length ? -60 : 0) + 'px,' +
    (dados.resultados.length ? 40 : 0) + 'px) rotate(-6deg)';
}
document.getElementById('form').addEventListener('submit', buscar);
buscar();
</script>
</body></html>`
}
